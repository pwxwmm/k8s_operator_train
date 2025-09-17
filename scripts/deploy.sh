#!/bin/bash

# Deploy script for PyJob Operator
set -e

# Configuration
OPERATOR_NAME="pyjob-operator"
VERSION=${VERSION:-"latest"}
REGISTRY=${REGISTRY:-"localhost:5000"}
IMAGE_NAME="${REGISTRY}/${OPERATOR_NAME}:${VERSION}"
NAMESPACE=${NAMESPACE:-"system"}

echo "Deploying PyJob Operator..."
echo "Image: ${IMAGE_NAME}"
echo "Namespace: ${NAMESPACE}"

# Check if kubectl is available
if ! command -v kubectl &> /dev/null; then
    echo "Error: kubectl is not installed or not in PATH"
    exit 1
fi

# Check if cluster is accessible
if ! kubectl cluster-info &> /dev/null; then
    echo "Error: Cannot connect to Kubernetes cluster"
    exit 1
fi

# Install CRDs
echo "Installing CRDs..."
make install

# Update the manager image in the deployment
echo "Updating manager image..."
cd config/manager
kustomize edit set image controller=${IMAGE_NAME}
cd ../..

# Deploy the operator
echo "Deploying operator..."
make deploy IMG=${IMAGE_NAME}

# Wait for deployment to be ready
echo "Waiting for deployment to be ready..."
kubectl wait --for=condition=available --timeout=300s deployment/pyjob-controller-manager -n ${NAMESPACE}

echo "Operator deployed successfully!"

# Show status
echo "Checking operator status..."
kubectl get pods -n ${NAMESPACE} -l control-plane=controller-manager

echo "Deployment completed!"
echo "You can now create PyJob resources using the examples in the examples/ directory."
