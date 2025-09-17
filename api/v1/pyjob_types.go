/*
Copyright 2025.

Author: mmwei3
Email: 1300042631@qq.com / mmwei3@iflytek.com
Date: 2025-08-16
Weather: Cloudy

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

package v1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// PyJobSpec defines the desired state of PyJob
type PyJobSpec struct {
	// +kubebuilder:validation:Required
	// Image is the container image to run the training job
	Image string `json:"image"`

	// +kubebuilder:validation:Optional
	// Command is the command to run in the container
	Command []string `json:"command,omitempty"`

	// +kubebuilder:validation:Minimum=0
	// +kubebuilder:default=0
	// GPU is the number of GPUs to request for the training job
	GPU int32 `json:"gpu,omitempty"`

	// +kubebuilder:validation:Optional
	// DatasetPath is the path to the dataset in the container
	DatasetPath string `json:"datasetPath,omitempty"`

	// +kubebuilder:validation:Optional
	// OutputPath is the path where the training output will be saved
	OutputPath string `json:"outputPath,omitempty"`

	// +kubebuilder:validation:Optional
	// NodeSelector specifies which nodes to run the job on
	NodeSelector map[string]string `json:"nodeSelector,omitempty"`

	// +kubebuilder:validation:Optional
	// Resources specifies resource requirements for the training job
	Resources *ResourceRequirements `json:"resources,omitempty"`

	// +kubebuilder:validation:Optional
	// RestartPolicy specifies the restart policy for the job
	// +kubebuilder:default="Never"
	RestartPolicy string `json:"restartPolicy,omitempty"`

	// +kubebuilder:validation:Optional
	// TimeoutSeconds specifies the timeout for the job in seconds
	TimeoutSeconds *int64 `json:"timeoutSeconds,omitempty"`

	// +kubebuilder:validation:Optional
	// BackoffLimit specifies the number of retries before giving up
	BackoffLimit *int32 `json:"backoffLimit,omitempty"`
}

// ResourceRequirements defines the resource requirements for the training job
type ResourceRequirements struct {
	// +kubebuilder:validation:Optional
	// CPU is the CPU requirement (e.g., "2", "100m")
	CPU string `json:"cpu,omitempty"`

	// +kubebuilder:validation:Optional
	// Memory is the memory requirement (e.g., "4Gi", "512Mi")
	Memory string `json:"memory,omitempty"`

	// +kubebuilder:validation:Optional
	// Storage is the storage requirement (e.g., "10Gi")
	Storage string `json:"storage,omitempty"`
}

// PyJobStatus defines the observed state of PyJob
type PyJobStatus struct {
	// Phase represents the current phase of the PyJob
	// +kubebuilder:validation:Enum=Pending;Running;Succeeded;Failed;Unknown
	Phase string `json:"phase,omitempty"`

	// Message provides additional information about the current status
	Message string `json:"message,omitempty"`

	// StartTime is when the job started running
	StartTime *metav1.Time `json:"startTime,omitempty"`

	// CompletionTime is when the job completed
	CompletionTime *metav1.Time `json:"completionTime,omitempty"`

	// Active is the number of active pods for this job
	Active int32 `json:"active,omitempty"`

	// Succeeded is the number of pods which reached phase Succeeded
	Succeeded int32 `json:"succeeded,omitempty"`

	// Failed is the number of pods which reached phase Failed
	Failed int32 `json:"failed,omitempty"`

	// JobName is the name of the underlying Kubernetes Job
	JobName string `json:"jobName,omitempty"`

	// Conditions represent the latest available observations of an object's state
	Conditions []PyJobCondition `json:"conditions,omitempty"`
}

// PyJobCondition describes the state of a PyJob at a certain point
type PyJobCondition struct {
	// Type of PyJob condition
	Type PyJobConditionType `json:"type"`

	// Status of the condition, one of True, False, Unknown
	Status metav1.ConditionStatus `json:"status"`

	// Last time the condition transitioned from one status to another
	LastTransitionTime metav1.Time `json:"lastTransitionTime,omitempty"`

	// The reason for the condition's last transition
	Reason string `json:"reason,omitempty"`

	// A human readable message indicating details about the transition
	Message string `json:"message,omitempty"`
}

// PyJobConditionType defines the types of conditions for PyJob
type PyJobConditionType string

const (
	// PyJobCreated indicates that the PyJob has been created
	PyJobCreated PyJobConditionType = "Created"

	// PyJobRunning indicates that the PyJob is running
	PyJobRunning PyJobConditionType = "Running"

	// PyJobCompleted indicates that the PyJob has completed successfully
	PyJobCompleted PyJobConditionType = "Completed"

	// PyJobFailed indicates that the PyJob has failed
	PyJobFailed PyJobConditionType = "Failed"

	// PyJobTimeout indicates that the PyJob has timed out
	PyJobTimeout PyJobConditionType = "Timeout"
)

//+kubebuilder:object:root=true
//+kubebuilder:subresource:status
//+kubebuilder:resource:shortName=pj
//+kubebuilder:printcolumn:name="Phase",type="string",JSONPath=".status.phase"
//+kubebuilder:printcolumn:name="Age",type="date",JSONPath=".metadata.creationTimestamp"
//+kubebuilder:printcolumn:name="GPU",type="integer",JSONPath=".spec.gpu"
//+kubebuilder:printcolumn:name="Active",type="integer",JSONPath=".status.active"
//+kubebuilder:printcolumn:name="Succeeded",type="integer",JSONPath=".status.succeeded"
//+kubebuilder:printcolumn:name="Failed",type="integer",JSONPath=".status.failed"

// PyJob is the Schema for the pyjobs API
type PyJob struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   PyJobSpec   `json:"spec,omitempty"`
	Status PyJobStatus `json:"status,omitempty"`
}

//+kubebuilder:object:root=true

// PyJobList contains a list of PyJob
type PyJobList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []PyJob `json:"items"`
}

func init() {
	SchemeBuilder.Register(&PyJob{}, &PyJobList{})
}
