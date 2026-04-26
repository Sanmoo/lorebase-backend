#!/bin/bash
set -e

echo "Building experience-bff..."
cd "$(dirname "$0")/.."
GOOS=linux GOARCH=amd64 go build -o bin/bootstrap ./cmd/api
zip bin/bootstrap.zip bin/bootstrap

echo "Deploying to AWS..."
cd terraform
terraform init
terraform apply -auto-approve -var-file="dev.tfvars"

echo "Done!"
echo "API Gateway Endpoint: $(terraform output -raw api_gateway_endpoint)"
echo "Cognito User Pool ID: $(terraform output -raw cognito_user_pool_id)"
echo "Cognito Client ID: $(terraform output -raw cognito_client_id)"
