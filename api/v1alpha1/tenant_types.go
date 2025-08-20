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

package v1alpha1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// TenantSpec defines the desired state of Tenant
type TenantSpec struct {
	// Owner defines the user or group that owns this tenant
	Owner Subject `json:"owner"`

	// Namespaces is the list of namespaces assigned to this tenant
	Namespaces []string `json:"namespaces"`

	// ResourceQuota defines optional resource quotas to apply to tenant namespaces
	ResourceQuota *ResourceQuotaSpec `json:"resourceQuota,omitempty"`

	// LimitRange defines optional default limits for pods/containers
	LimitRange *LimitRangeSpec `json:"limitRange,omitempty"`
}

// Subject represents a user or group that owns or has access to a tenant
type Subject struct {
	// Kind is either "User" or "Group"
	Kind string `json:"kind"` // User | Group

	// Name of the user or group
	Name string `json:"name"`
}

// LimitRangeSpec defines default CPU and memory limits for containers
type LimitRangeSpec struct {
	DefaultCPU    string `json:"defaultCpu"`
	DefaultMemory string `json:"defaultMemory"`
	MaxCPU        string `json:"maxCpu,omitempty"`
	MaxMemory     string `json:"maxMemory,omitempty"`
}

// ResourceQuotaSpec defines CPU and memory quotas
type ResourceQuotaSpec struct {
	CPU    string `json:"cpu"`
	Memory string `json:"memory"`
}

// TenantStatus defines the observed state of Tenant.
type TenantStatus struct {
	// Conditions provide the latest available observations of the tenant's state
	Conditions []metav1.Condition `json:"conditions,omitempty"`

	// Phase indicates the current phase of the tenant (e.g., Creating, Ready, Failed)
	Phase string `json:"phase,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status

// Tenant is the Schema for the tenants API
type Tenant struct {
	metav1.TypeMeta `json:",inline"`

	// metadata is a standard object metadata
	// +optional
	metav1.ObjectMeta `json:"metadata,omitempty,omitzero"`

	// spec defines the desired state of Tenant
	// +required
	Spec TenantSpec `json:"spec"`

	// status defines the observed state of Tenant
	// +optional
	Status TenantStatus `json:"status,omitempty,omitzero"`
}

// +kubebuilder:object:root=true

// TenantList contains a list of Tenant
type TenantList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []Tenant `json:"items"`
}

func init() {
	SchemeBuilder.Register(&Tenant{}, &TenantList{})
}
