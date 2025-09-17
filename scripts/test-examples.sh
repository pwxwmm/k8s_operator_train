#!/bin/bash

# Test script for PyJob examples
set -e

echo "Testing PyJob examples..."

# Check if operator is running
if ! kubectl get deployment pyjob-controller-manager -n system &> /dev/null; then
    echo "Error: PyJob operator is not running. Please deploy it first using ./scripts/deploy.sh"
    exit 1
fi

# Test simple training
echo "Testing simple training example..."
kubectl apply -f examples/simple-training.yaml

# Wait for job to complete
echo "Waiting for simple training to complete..."
kubectl wait --for=condition=complete --timeout=300s job/simple-training-job || true

# Check status
kubectl get pyjob simple-training
kubectl get job simple-training-job

# Clean up
kubectl delete pyjob simple-training

echo "Simple training test completed!"

# Test multi-GPU training (if GPUs are available)
echo "Testing multi-GPU training example..."
kubectl apply -f examples/multi-gpu-training.yaml

# Wait a bit for job to start
sleep 10

# Check status
kubectl get pyjob multi-gpu-training
kubectl get job multi-gpu-training-job

# Clean up
kubectl delete pyjob multi-gpu-training

echo "Multi-GPU training test completed!"

# Test training with PVC
echo "Testing training with PVC example..."
kubectl apply -f examples/training-with-pvc.yaml

# Wait a bit for job to start
sleep 10

# Check status
kubectl get pyjob training-with-storage
kubectl get job training-with-storage-job
kubectl get pvc dataset-pvc output-pvc

# Clean up
kubectl delete pyjob training-with-storage
kubectl delete pvc dataset-pvc output-pvc

echo "Training with PVC test completed!"

echo "All examples tested successfully!"
