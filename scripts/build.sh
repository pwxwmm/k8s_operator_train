#!/bin/bash

# Build script for PyJob Operator
set -e

# Configuration
OPERATOR_NAME="pyjob-operator"
VERSION=${VERSION:-"latest"}
REGISTRY=${REGISTRY:-"localhost:5000"}
IMAGE_NAME="${REGISTRY}/${OPERATOR_NAME}:${VERSION}"

echo "Building PyJob Operator..."
echo "Image: ${IMAGE_NAME}"

# Generate code
echo "Generating code..."
make generate

# Generate manifests
echo "Generating manifests..."
make manifests

# Build the binary
echo "Building binary..."
make build

# Build Docker image
echo "Building Docker image..."
docker build -t ${IMAGE_NAME} .

echo "Build completed successfully!"
echo "Image: ${IMAGE_NAME}"

# Optional: Push to registry
if [ "$PUSH" = "true" ]; then
    echo "Pushing image to registry..."
    docker push ${IMAGE_NAME}
    echo "Image pushed successfully!"
fi
