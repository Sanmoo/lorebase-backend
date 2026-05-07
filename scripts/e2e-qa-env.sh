#!/bin/bash
set -euo pipefail

export E2E_ENVIRONMENT=qa
export E2E_DYNAMODB_ENDPOINT=""
export E2E_AWS_REGION=us-east-1
export TF_WORKSPACE=qa

export E2E_BFF_BASE_URL=$(TF_WORKSPACE=$TF_WORKSPACE terraform -chdir=experience-bff/terraform output -raw api_gateway_endpoint)
export E2E_SERIES_TABLE_NAME=$(TF_WORKSPACE=$TF_WORKSPACE terraform -chdir=series-catalog/terraform output -raw table_name)
export E2E_TRACKING_TABLE_NAME=$(TF_WORKSPACE=$TF_WORKSPACE terraform -chdir=user-tracking/terraform output -raw table_name)

export E2E_COGNITO_POOL_ID="${E2E_COGNITO_POOL_ID:?required}"
export E2E_COGNITO_CLIENT_ID="${E2E_COGNITO_CLIENT_ID:?required}"
export E2E_COGNITO_USERNAME="${E2E_COGNITO_USERNAME:?required}"
export E2E_COGNITO_PASSWORD="${E2E_COGNITO_PASSWORD:?required}"
