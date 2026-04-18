#!/bin/bash
set -e

echo "Building series-catalog..."
cd "$(dirname "$0")/.."
GOOS=linux GOARCH=amd64 go build -o bin/bootstrap ./cmd/api
zip bin/bootstrap.zip bin/bootstrap

echo "Deploying to AWS..."
cd terraform
terraform init
terraform apply -auto-approve \
  -var="tmdb_api_key=$TMDB_API_KEY"

echo "Done!"
echo "Function URL: $(terraform output -raw lambda_function_url)"
