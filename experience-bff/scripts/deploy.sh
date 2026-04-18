#!/bin/bash
set -e

echo "Building experience-bff..."
cd "$(dirname "$0")/.."
GOOS=linux GOARCH=amd64 go build -o bin/bootstrap ./cmd/api
zip bin/bootstrap.zip bin/bootstrap

echo "Deploying to AWS..."
cd terraform
terraform init
terraform apply -auto-approve \
  -var="series_catalog_url=$SERIES_CATALOG_URL" \
  -var="user_tracking_url=$USER_TRACKING_URL" \
  -var="recommendation_url=$RECOMMENDATION_URL"

echo "Done!"
echo "API Gateway Endpoint: $(terraform output -raw api_gateway_endpoint)"
echo "Cognito User Pool ID: $(terraform output -raw cognito_user_pool_id)"
echo "Cognito Client ID: $(terraform output -raw cognito_client_id)"
