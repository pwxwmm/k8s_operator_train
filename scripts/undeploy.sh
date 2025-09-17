#!/bin/bash

# Undeploy script for PyJob Operator
set -e

# Configuration
NAMESPACE=${NAMESPACE:-"system"}

echo "Undeploying PyJob Operator..."
echo "Namespace: ${NAMESPACE}"

# Check if kubectl is available
if ! command -v kubectl &> /dev/null; then
    echo "Error: kubectl is not installed or not in PATH"
    exit 1
fi

# Undeploy the operator
echo "Undeploying operator..."
make undeploy

# Uninstall CRDs
echo "Uninstalling CRDs..."
make uninstall

echo "Operator undeployed successfully!"

# Clean up any remaining resources
echo "Cleaning up remaining resources..."
kubectl delete namespace ${NAMESPACE} --ignore-not-found=true

echo "Cleanup completed!"
