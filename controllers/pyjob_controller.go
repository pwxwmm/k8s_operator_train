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

package controllers

import (
	"context"
	"fmt"
	"time"

	"k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/log"

	batchv1 "k8s.io/api/batch/v1"
	corev1 "k8s.io/api/core/v1"

	trainingv1 "github.com/pwxwmm/k8s_operator_train/api/v1"
)

// PyJobReconciler reconciles a PyJob object
type PyJobReconciler struct {
	client.Client
	Scheme *runtime.Scheme
}

//+kubebuilder:rbac:groups=training.example.com,resources=pyjobs,verbs=get;list;watch;create;update;patch;delete
//+kubebuilder:rbac:groups=training.example.com,resources=pyjobs/status,verbs=get;update;patch
//+kubebuilder:rbac:groups=training.example.com,resources=pyjobs/finalizers,verbs=update
//+kubebuilder:rbac:groups=batch,resources=jobs,verbs=get;list;watch;create;update;patch;delete
//+kubebuilder:rbac:groups="",resources=pods,verbs=get;list;watch;create;update;patch;delete
//+kubebuilder:rbac:groups="",resources=persistentvolumeclaims,verbs=get;list;watch;create;update;patch;delete

// Reconcile is part of the main kubernetes reconciliation loop which aims to
// move the current state of the cluster closer to the desired state.
func (r *PyJobReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	logger := log.FromContext(ctx)

	// Fetch the PyJob instance
	var pyjob trainingv1.PyJob
	if err := r.Get(ctx, req.NamespacedName, &pyjob); err != nil {
		if errors.IsNotFound(err) {
			logger.Info("PyJob resource not found. Ignoring since object must be deleted")
			return ctrl.Result{}, nil
		}
		logger.Error(err, "Failed to get PyJob")
		return ctrl.Result{}, err
	}

	// Check if the PyJob is being deleted
	if !pyjob.DeletionTimestamp.IsZero() {
		return r.handleDeletion(ctx, &pyjob)
	}

	// Add finalizer if not present
	if !containsString(pyjob.GetFinalizers(), "pyjob.finalizers.example.com") {
		pyjob.SetFinalizers(append(pyjob.GetFinalizers(), "pyjob.finalizers.example.com"))
		if err := r.Update(ctx, &pyjob); err != nil {
			return ctrl.Result{}, err
		}
		return ctrl.Result{Requeue: true}, nil
	}

	// Update status to Pending if not set
	if pyjob.Status.Phase == "" {
		pyjob.Status.Phase = "Pending"
		pyjob.Status.Message = "PyJob is pending"
		if err := r.Status().Update(ctx, &pyjob); err != nil {
			logger.Error(err, "Failed to update PyJob status")
			return ctrl.Result{}, err
		}
		return ctrl.Result{Requeue: true}, nil
	}

	// Check if the underlying Job exists
	jobName := fmt.Sprintf("%s-job", pyjob.Name)
	var job batchv1.Job
	err := r.Get(ctx, types.NamespacedName{Name: jobName, Namespace: pyjob.Namespace}, &job)

	if err != nil && errors.IsNotFound(err) {
		// Job doesn't exist, create it
		logger.Info("Creating new Job for PyJob", "PyJob", pyjob.Name, "Job", jobName)
		if err := r.createJob(ctx, &pyjob, jobName); err != nil {
			logger.Error(err, "Failed to create Job")
			pyjob.Status.Phase = "Failed"
			pyjob.Status.Message = fmt.Sprintf("Failed to create Job: %v", err)
			r.Status().Update(ctx, &pyjob)
			return ctrl.Result{}, err
		}

		pyjob.Status.Phase = "Running"
		pyjob.Status.Message = "Job created successfully"
		pyjob.Status.JobName = jobName
		now := metav1.Now()
		pyjob.Status.StartTime = &now
		if err := r.Status().Update(ctx, &pyjob); err != nil {
			logger.Error(err, "Failed to update PyJob status")
			return ctrl.Result{}, err
		}

		return ctrl.Result{RequeueAfter: time.Second * 30}, nil
	} else if err != nil {
		logger.Error(err, "Failed to get Job")
		return ctrl.Result{}, err
	}

	// Job exists, update status based on Job status
	return r.updatePyJobStatus(ctx, &pyjob, &job)
}

// createJob creates a Kubernetes Job for the PyJob
func (r *PyJobReconciler) createJob(ctx context.Context, pyjob *trainingv1.PyJob, jobName string) error {
	// Set default values
	if pyjob.Spec.RestartPolicy == "" {
		pyjob.Spec.RestartPolicy = "Never"
	}
	if pyjob.Spec.BackoffLimit == nil {
		backoffLimit := int32(3)
		pyjob.Spec.BackoffLimit = &backoffLimit
	}

	// Create resource requirements
	resourceRequirements := corev1.ResourceRequirements{}
	if pyjob.Spec.Resources != nil {
		if pyjob.Spec.Resources.CPU != "" {
			resourceRequirements.Requests = make(corev1.ResourceList)
			resourceRequirements.Limits = make(corev1.ResourceList)
			resourceRequirements.Requests[corev1.ResourceCPU] = resource.MustParse(pyjob.Spec.Resources.CPU)
			resourceRequirements.Limits[corev1.ResourceCPU] = resource.MustParse(pyjob.Spec.Resources.CPU)
		}
		if pyjob.Spec.Resources.Memory != "" {
			if resourceRequirements.Requests == nil {
				resourceRequirements.Requests = make(corev1.ResourceList)
				resourceRequirements.Limits = make(corev1.ResourceList)
			}
			resourceRequirements.Requests[corev1.ResourceMemory] = resource.MustParse(pyjob.Spec.Resources.Memory)
			resourceRequirements.Limits[corev1.ResourceMemory] = resource.MustParse(pyjob.Spec.Resources.Memory)
		}
	}

	// Add GPU resources if specified
	if pyjob.Spec.GPU > 0 {
		if resourceRequirements.Limits == nil {
			resourceRequirements.Limits = make(corev1.ResourceList)
		}
		resourceRequirements.Limits["nvidia.com/gpu"] = *resource.NewQuantity(int64(pyjob.Spec.GPU), resource.DecimalSI)
	}

	// Create container
	container := corev1.Container{
		Name:    "trainer",
		Image:   pyjob.Spec.Image,
		Command: pyjob.Spec.Command,
		Resources: resourceRequirements,
	}

	// Add volume mounts if dataset or output paths are specified
	if pyjob.Spec.DatasetPath != "" || pyjob.Spec.OutputPath != "" {
		volumeMounts := []corev1.VolumeMount{}
		volumes := []corev1.Volume{}

		if pyjob.Spec.DatasetPath != "" {
			volumeMounts = append(volumeMounts, corev1.VolumeMount{
				Name:      "dataset",
				MountPath: pyjob.Spec.DatasetPath,
			})
			volumes = append(volumes, corev1.Volume{
				Name: "dataset",
				VolumeSource: corev1.VolumeSource{
					PersistentVolumeClaim: &corev1.PersistentVolumeClaimVolumeSource{
						ClaimName: fmt.Sprintf("%s-dataset", pyjob.Name),
					},
				},
			})
		}

		if pyjob.Spec.OutputPath != "" {
			volumeMounts = append(volumeMounts, corev1.VolumeMount{
				Name:      "output",
				MountPath: pyjob.Spec.OutputPath,
			})
			volumes = append(volumes, corev1.Volume{
				Name: "output",
				VolumeSource: corev1.VolumeSource{
					PersistentVolumeClaim: &corev1.PersistentVolumeClaimVolumeSource{
						ClaimName: fmt.Sprintf("%s-output", pyjob.Name),
					},
				},
			})
		}

		container.VolumeMounts = volumeMounts
		container.Volumes = volumes
	}

	// Create PodSpec
	podSpec := corev1.PodSpec{
		Containers: []corev1.Container{container},
		RestartPolicy: corev1.RestartPolicy(pyjob.Spec.RestartPolicy),
	}

	if pyjob.Spec.NodeSelector != nil {
		podSpec.NodeSelector = pyjob.Spec.NodeSelector
	}

	// Create Job
	job := &batchv1.Job{
		ObjectMeta: metav1.ObjectMeta{
			Name:      jobName,
			Namespace: pyjob.Namespace,
			Labels: map[string]string{
				"app":        "pyjob",
				"pyjob-name": pyjob.Name,
			},
		},
		Spec: batchv1.JobSpec{
			Template: corev1.PodTemplateSpec{
				ObjectMeta: metav1.ObjectMeta{
					Labels: map[string]string{
						"app":        "pyjob",
						"pyjob-name": pyjob.Name,
					},
				},
				Spec: podSpec,
			},
			BackoffLimit: pyjob.Spec.BackoffLimit,
		},
	}

	// Set owner reference
	if err := ctrl.SetControllerReference(pyjob, job, r.Scheme); err != nil {
		return err
	}

	return r.Create(ctx, job)
}

// updatePyJobStatus updates the PyJob status based on the underlying Job status
func (r *PyJobReconciler) updatePyJobStatus(ctx context.Context, pyjob *trainingv1.PyJob, job *batchv1.Job) (ctrl.Result, error) {
	logger := log.FromContext(ctx)

	// Update basic status
	pyjob.Status.Active = job.Status.Active
	pyjob.Status.Succeeded = job.Status.Succeeded
	pyjob.Status.Failed = job.Status.Failed

	// Update phase based on Job status
	oldPhase := pyjob.Status.Phase
	if job.Status.Succeeded > 0 {
		pyjob.Status.Phase = "Succeeded"
		pyjob.Status.Message = "Training job completed successfully"
		if pyjob.Status.CompletionTime == nil {
			now := metav1.Now()
			pyjob.Status.CompletionTime = &now
		}
	} else if job.Status.Failed > 0 {
		pyjob.Status.Phase = "Failed"
		pyjob.Status.Message = "Training job failed"
		if pyjob.Status.CompletionTime == nil {
			now := metav1.Now()
			pyjob.Status.CompletionTime = &now
		}
	} else if job.Status.Active > 0 {
		pyjob.Status.Phase = "Running"
		pyjob.Status.Message = "Training job is running"
	} else {
		pyjob.Status.Phase = "Pending"
		pyjob.Status.Message = "Training job is pending"
	}

	// Update conditions
	r.updateConditions(pyjob, job)

	// Update status if phase changed
	if oldPhase != pyjob.Status.Phase {
		logger.Info("PyJob phase changed", "PyJob", pyjob.Name, "OldPhase", oldPhase, "NewPhase", pyjob.Status.Phase)
		if err := r.Status().Update(ctx, pyjob); err != nil {
			logger.Error(err, "Failed to update PyJob status")
			return ctrl.Result{}, err
		}
	}

	// Check for timeout
	if pyjob.Spec.TimeoutSeconds != nil && pyjob.Status.StartTime != nil {
		timeout := time.Duration(*pyjob.Spec.TimeoutSeconds) * time.Second
		if time.Since(pyjob.Status.StartTime.Time) > timeout {
			logger.Info("PyJob timed out", "PyJob", pyjob.Name, "Timeout", timeout)
			pyjob.Status.Phase = "Failed"
			pyjob.Status.Message = "Training job timed out"
			if err := r.Status().Update(ctx, pyjob); err != nil {
				logger.Error(err, "Failed to update PyJob status")
				return ctrl.Result{}, err
			}
			return ctrl.Result{}, nil
		}
	}

	// Continue reconciling if job is still running
	if pyjob.Status.Phase == "Running" || pyjob.Status.Phase == "Pending" {
		return ctrl.Result{RequeueAfter: time.Second * 30}, nil
	}

	return ctrl.Result{}, nil
}

// updateConditions updates the conditions for the PyJob
func (r *PyJobReconciler) updateConditions(pyjob *trainingv1.PyJob, job *batchv1.Job) {
	now := metav1.Now()
	
	// Update or add conditions based on current status
	conditions := []trainingv1.PyJobCondition{}
	
	switch pyjob.Status.Phase {
	case "Succeeded":
		conditions = append(conditions, trainingv1.PyJobCondition{
			Type:               trainingv1.PyJobCompleted,
			Status:             metav1.ConditionTrue,
			LastTransitionTime: now,
			Reason:             "JobCompleted",
			Message:            "Training job completed successfully",
		})
	case "Failed":
		conditions = append(conditions, trainingv1.PyJobCondition{
			Type:               trainingv1.PyJobFailed,
			Status:             metav1.ConditionTrue,
			LastTransitionTime: now,
			Reason:             "JobFailed",
			Message:            "Training job failed",
		})
	case "Running":
		conditions = append(conditions, trainingv1.PyJobCondition{
			Type:               trainingv1.PyJobRunning,
			Status:             metav1.ConditionTrue,
			LastTransitionTime: now,
			Reason:             "JobRunning",
			Message:            "Training job is running",
		})
	}
	
	pyjob.Status.Conditions = conditions
}

// handleDeletion handles the deletion of PyJob resources
func (r *PyJobReconciler) handleDeletion(ctx context.Context, pyjob *trainingv1.PyJob) (ctrl.Result, error) {
	logger := log.FromContext(ctx)
	logger.Info("Handling PyJob deletion", "PyJob", pyjob.Name)

	// Remove finalizer
	pyjob.SetFinalizers(removeString(pyjob.GetFinalizers(), "pyjob.finalizers.example.com"))
	if err := r.Update(ctx, pyjob); err != nil {
		logger.Error(err, "Failed to remove finalizer")
		return ctrl.Result{}, err
	}

	logger.Info("PyJob deletion completed", "PyJob", pyjob.Name)
	return ctrl.Result{}, nil
}

// SetupWithManager sets up the controller with the Manager.
func (r *PyJobReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&trainingv1.PyJob{}).
		Owns(&batchv1.Job{}).
		Complete(r)
}

// Helper functions
func containsString(slice []string, s string) bool {
	for _, item := range slice {
		if item == s {
			return true
		}
	}
	return false
}

func removeString(slice []string, s string) []string {
	var result []string
	for _, item := range slice {
		if item != s {
			result = append(result, item)
		}
	}
	return result
}
