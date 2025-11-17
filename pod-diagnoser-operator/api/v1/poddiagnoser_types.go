package v1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// PodDiagnoserSpec defines the desired state of PodDiagnoser
type PodDiagnoserSpec struct {
	// TargetLabels specifies which pods to monitor based on labels
	// +optional
	TargetLabels map[string]string `json:"targetLabels,omitempty"`
	// EnableAnnotations determines whether to add diagnostic annotations
	// +optional
	EnableAnnotations bool `json:"enableAnnotations,omitempty"`
	// RemediationAction specifies what action to take when crashes are detected
	// +optional
	RemediationAction string `json:"remediationAction,omitempty"`
}

// PodDiagnoserStatus defines the observed state of PodDiagnoser
type PodDiagnoserStatus struct {
	// LastProcessedPod is the last pod that was processed
	// +optional
	LastProcessedPod string `json:"lastProcessedPod,omitempty"`
	// DiagnosedPods contains the count of pods that have been diagnosed
	// +optional
	DiagnosedPods int `json:"diagnosedPods,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// PodDiagnoser is the Schema for the poddiagnosers API
type PodDiagnoser struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   PodDiagnoserSpec   `json:"spec,omitempty"`
	Status PodDiagnoserStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true
// PodDiagnoserList contains a list of PodDiagnoser
type PodDiagnoserList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []PodDiagnoser `json:"items"`
}

func init() {
	SchemeBuilder.Register(&PodDiagnoser{}, &PodDiagnoserList{})
}
