#!/bin/bash

set -e

# Get the script directory
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_DIR="$(dirname "$SCRIPT_DIR")"

# Create bin directory if it doesn't exist
mkdir -p "$PROJECT_DIR/bin"

echo "Building Go binary for Lambda..."

# Build for AWS Lambda (ARM64 for Graviton2 - optimized)
cd "$PROJECT_DIR"
GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -o bin/bootstrap ./cmd/api

# Create the zip file
cd "$PROJECT_DIR/bin"
zip bootstrap.zip bootstrap
rm bootstrap

echo "Go binary built successfully."
echo ""
echo "Running Terraform apply..."

# Run terraform
cd "$PROJECT_DIR/terraform"
terraform init
terraform apply

echo ""
echo "Deployment complete!"
