#!/bin/bash
set -e

echo "Building game-catalog..."
cd "$(dirname "$0")/.."
GOOS=linux GOARCH=amd64 go build -o bin/bootstrap ./cmd/api
zip bin/bootstrap.zip bin/bootstrap

echo "Deploying to AWS..."
cd terraform
terraform init
terraform apply -auto-approve \
	-var="twitch_client_id=$TWITCH_CLIENT_ID" \
	-var="twitch_client_secret=$TWITCH_CLIENT_SECRET"

echo "Done!"
echo "Function URL: $(terraform output -raw lambda_function_url)"
