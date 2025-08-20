/*
Copyright 2025.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package controller

import (
	"context"
	"fmt"

	corev1 "k8s.io/api/core/v1"
	rbacv1 "k8s.io/api/rbac/v1"
	"k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	logf "sigs.k8s.io/controller-runtime/pkg/log"

	kubetenantv1alpha1 "antware.xyz/kubetenant/api/v1alpha1"
)

// TenantReconciler reconciles a Tenant object
type TenantReconciler struct {
	client.Client
	Scheme *runtime.Scheme
}

// +kubebuilder:rbac:groups=kubetenant.antware.xyz,resources=tenants,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=kubetenant.antware.xyz,resources=tenants/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=kubetenant.antware.xyz,resources=tenants/finalizers,verbs=update
//+kubebuilder:rbac:groups="",resources=namespaces,verbs=get;list;create;update;patch
//+kubebuilder:rbac:groups="",resources=resourcequotas;limitranges,verbs=get;create;update;patch
//+kubebuilder:rbac:groups=rbac.authorization.k8s.io,resources=rolebindings,verbs=get;create;update;patch

func (r *TenantReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	log := logf.FromContext(ctx)

	var tenant kubetenantv1alpha1.Tenant
	if err := r.Get(ctx, req.NamespacedName, &tenant); err != nil {
		if errors.IsNotFound(err) {
			return ctrl.Result{}, nil // Tenant deleted
		}
		return ctrl.Result{}, err
	}

	// Reconcile each namespace
	for _, nsName := range tenant.Spec.Namespaces {
		if err := r.reconcileNamespace(ctx, nsName, tenant); err != nil {
			log.Error(err, "failed to reconcile namespace", "namespace", nsName)
			return ctrl.Result{}, err
		}

		if tenant.Spec.ResourceQuota != nil {
			if err := r.reconcileResourceQuota(ctx, nsName, tenant); err != nil {
				return ctrl.Result{}, err
			}
		}

		if tenant.Spec.LimitRange != nil {
			if err := r.reconcileLimitRange(ctx, nsName, tenant); err != nil {
				return ctrl.Result{}, err
			}
		}

		if err := r.reconcileRBAC(ctx, nsName, tenant); err != nil {
			return ctrl.Result{}, err
		}
	}

	// Optionally update status here
	tenant.Status.Phase = "Ready"
	if err := r.Status().Update(ctx, &tenant); err != nil {
		log.Error(err, "failed to update status")
		return ctrl.Result{}, err
	}

	return ctrl.Result{}, nil
}

// SetupWithManager sets up the controller with the Manager.
func (r *TenantReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&kubetenantv1alpha1.Tenant{}).
		Named("tenant").
		Complete(r)
}

func (r *TenantReconciler) reconcileNamespace(ctx context.Context, name string, tenant kubetenantv1alpha1.Tenant) error {
	var ns corev1.Namespace
	err := r.Get(ctx, types.NamespacedName{Name: name}, &ns)
	if errors.IsNotFound(err) {
		ns = corev1.Namespace{
			ObjectMeta: metav1.ObjectMeta{
				Name: name,
				Labels: map[string]string{
					"tenant": tenant.Name,
				},
			},
		}
		return r.Create(ctx, &ns)
	} else if err != nil {
		return err
	}

	// Update labels if missing
	if ns.Labels["tenant"] != tenant.Name {
		ns.Labels["tenant"] = tenant.Name
		return r.Update(ctx, &ns)
	}

	return nil
}

func (r *TenantReconciler) reconcileResourceQuota(ctx context.Context, namespace string, tenant kubetenantv1alpha1.Tenant) error {
	quotaName := "tenant-quota"
	var rq corev1.ResourceQuota
	err := r.Get(ctx, types.NamespacedName{Namespace: namespace, Name: quotaName}, &rq)
	spec := tenant.Spec.ResourceQuota
	rqSpec := corev1.ResourceQuota{
		ObjectMeta: metav1.ObjectMeta{
			Name:      quotaName,
			Namespace: namespace,
		},
		Spec: corev1.ResourceQuotaSpec{
			Hard: corev1.ResourceList{
				corev1.ResourceCPU:    resourceMustParse(spec.CPU),
				corev1.ResourceMemory: resourceMustParse(spec.Memory),
			},
		},
	}

	if errors.IsNotFound(err) {
		return r.Create(ctx, &rqSpec)
	} else if err != nil {
		return err
	}

	rq.Spec = rqSpec.Spec
	return r.Update(ctx, &rq)
}

func (r *TenantReconciler) reconcileLimitRange(ctx context.Context, namespace string, tenant kubetenantv1alpha1.Tenant) error {
	lrName := "tenant-limits"
	var lr corev1.LimitRange
	err := r.Get(ctx, types.NamespacedName{Namespace: namespace, Name: lrName}, &lr)
	spec := tenant.Spec.LimitRange
	limits := corev1.LimitRangeItem{
		Type: corev1.LimitTypeContainer,
		Default: corev1.ResourceList{
			corev1.ResourceCPU:    resourceMustParse(spec.DefaultCPU),
			corev1.ResourceMemory: resourceMustParse(spec.DefaultMemory),
		},
	}

	if spec.MaxCPU != "" {
		limits.Max = corev1.ResourceList{
			corev1.ResourceCPU:    resourceMustParse(spec.MaxCPU),
			corev1.ResourceMemory: resourceMustParse(spec.MaxMemory),
		}
	}

	lrSpec := corev1.LimitRange{
		ObjectMeta: metav1.ObjectMeta{
			Name:      lrName,
			Namespace: namespace,
		},
		Spec: corev1.LimitRangeSpec{
			Limits: []corev1.LimitRangeItem{limits},
		},
	}

	if errors.IsNotFound(err) {
		return r.Create(ctx, &lrSpec)
	} else if err != nil {
		return err
	}

	lr.Spec = lrSpec.Spec
	return r.Update(ctx, &lr)
}

func (r *TenantReconciler) reconcileRBAC(ctx context.Context, namespace string, tenant kubetenantv1alpha1.Tenant) error {
	rbName := "tenant-owner"
	subject := rbacv1.Subject{
		Kind: tenant.Spec.Owner.Kind,
		Name: tenant.Spec.Owner.Name,
	}

	roleBinding := rbacv1.RoleBinding{
		ObjectMeta: metav1.ObjectMeta{
			Name:      rbName,
			Namespace: namespace,
		},
		Subjects: []rbacv1.Subject{subject},
		RoleRef: rbacv1.RoleRef{
			Kind:     "ClusterRole",
			Name:     "admin", // Or a custom role you create
			APIGroup: "rbac.authorization.k8s.io",
		},
	}

	var existing rbacv1.RoleBinding
	err := r.Get(ctx, types.NamespacedName{Namespace: namespace, Name: rbName}, &existing)
	if errors.IsNotFound(err) {
		return r.Create(ctx, &roleBinding)
	} else if err != nil {
		return err
	}

	existing.Subjects = roleBinding.Subjects
	return r.Update(ctx, &existing)
}

func resourceMustParse(str string) resource.Quantity {
	qty, err := resource.ParseQuantity(str)
	if err != nil {
		panic(fmt.Sprintf("invalid resource quantity: %s", str))
	}
	return qty
}
