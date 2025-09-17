#!/bin/bash

# Development setup script for PyJob Operator
set -e

echo "Setting up development environment for PyJob Operator..."

# Check if required tools are installed
check_tool() {
    if ! command -v $1 &> /dev/null; then
        echo "Error: $1 is not installed or not in PATH"
        echo "Please install $1 and try again"
        exit 1
    fi
}

echo "Checking required tools..."
check_tool "go"
check_tool "kubectl"
check_tool "docker"
check_tool "make"

# Check Go version
GO_VERSION=$(go version | awk '{print $3}' | sed 's/go//')
REQUIRED_VERSION="1.21"
if [ "$(printf '%s\n' "$REQUIRED_VERSION" "$GO_VERSION" | sort -V | head -n1)" != "$REQUIRED_VERSION" ]; then
    echo "Error: Go version $GO_VERSION is too old. Required version: $REQUIRED_VERSION or higher"
    exit 1
fi

echo "Installing dependencies..."
go mod tidy

echo "Generating code..."
make generate

echo "Generating manifests..."
make manifests

echo "Running tests..."
make test

echo "Development environment setup completed successfully!"

echo ""
echo "Next steps:"
echo "1. Build the operator: ./scripts/build.sh"
echo "2. Deploy to cluster: ./scripts/deploy.sh"
echo "3. Test with examples: kubectl apply -f examples/simple-training.yaml"
echo ""
echo "Development commands:"
echo "- Run locally: make run"
echo "- Build binary: make build"
echo "- Run tests: make test"
echo "- Generate manifests: make manifests"
