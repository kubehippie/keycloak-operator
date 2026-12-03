/*
Copyright 2026 Thomas Boerger <thomas@webhippie.de>.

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
	"github.com/kubehippie/keycloak-operator/api/common"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// OptionalScopesSpec defines the desired state of OptionalScopes.
type OptionalScopesSpec struct {
	// clientRef references the OpenIDClient whose optional client scopes are managed.
	// +required
	ClientRef *common.ClientRef `json:"clientRef"`

	// optionalScopes lists the client scope names that should be attached to the
	// client as optional scopes.
	// +kubebuilder:validation:MinItems=1
	// +required
	OptionalScopes []string `json:"optionalScopes"`
}

// OptionalScopesStatus defines the observed state of OptionalScopes.
type OptionalScopesStatus struct {
	// For Kubernetes API conventions, see:
	// https://github.com/kubernetes/community/blob/master/contributors/devel/sig-architecture/api-conventions.md#typical-status-properties

	// conditions represent the current state of the OptionalScopes resource.
	// Each condition has a unique type and reflects the status of a specific aspect of the resource.
	//
	// Standard condition types include:
	// - "Available": the resource is fully functional
	// - "Progressing": the resource is being created or updated
	// - "Degraded": the resource failed to reach or maintain its desired state
	//
	// The status of each condition is one of True, False, or Unknown.
	// +listType=map
	// +listMapKey=type
	// +optional
	Conditions []metav1.Condition `json:"conditions,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:printcolumn:name="Client",type=string,JSONPath=`.spec.clientRef.name`

// OptionalScopes is the Schema for the optionalscopes API.
type OptionalScopes struct {
	metav1.TypeMeta `json:",inline"`

	// metadata is a standard object metadata
	// +optional
	metav1.ObjectMeta `json:"metadata,omitempty,omitzero"`

	// spec defines the desired state of OptionalScopes
	// +required
	Spec OptionalScopesSpec `json:"spec"`

	// status defines the observed state of OptionalScopes
	// +optional
	Status OptionalScopesStatus `json:"status,omitempty,omitzero"`
}

// +kubebuilder:object:root=true

// OptionalScopesList contains a list of OptionalScopes.
type OptionalScopesList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []OptionalScopes `json:"items"`
}

func init() {
	SchemeBuilder.Register(&OptionalScopes{}, &OptionalScopesList{})
}
