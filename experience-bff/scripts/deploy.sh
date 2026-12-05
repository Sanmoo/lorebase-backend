#!/bin/bash
set -e

echo "Building experience-bff..."
cd "$(dirname "$0")/.."
GOOS=linux GOARCH=amd64 go build -o bin/bootstrap ./cmd/api
zip bin/bootstrap.zip bin/bootstrap

echo "Deploying to AWS..."
cd terraform
: "${TF_STATE_BUCKET:?defina TF_STATE_BUCKET com o bucket do state remoto}"
export TF_VAR_tf_state_bucket="$TF_STATE_BUCKET"
terraform init -backend-config="bucket=$TF_STATE_BUCKET"
terraform apply -auto-approve -var-file="dev.tfvars"

echo "Done!"
echo "API Gateway Endpoint: $(terraform output -raw api_gateway_endpoint)"
echo "Cognito User Pool ID: $(terraform output -raw cognito_user_pool_id)"
echo "Cognito Client ID: $(terraform output -raw cognito_client_id)"
