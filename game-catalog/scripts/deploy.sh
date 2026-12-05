#!/bin/bash
set -e

echo "Building game-catalog..."
cd "$(dirname "$0")/.."
GOOS=linux GOARCH=amd64 go build -o bin/bootstrap ./cmd/api
zip bin/bootstrap.zip bin/bootstrap

echo "Deploying to AWS..."
cd terraform
: "${TF_STATE_BUCKET:?defina TF_STATE_BUCKET com o bucket do state remoto}"
export TF_VAR_tf_state_bucket="$TF_STATE_BUCKET"
terraform init -backend-config="bucket=$TF_STATE_BUCKET"
terraform apply -auto-approve \
	-var="twitch_client_id=$TWITCH_CLIENT_ID" \
	-var="twitch_client_secret=$TWITCH_CLIENT_SECRET"

echo "Done!"
echo "Function URL: $(terraform output -raw lambda_function_url)"
