#!/bin/bash
set -euo pipefail

export E2E_ENVIRONMENT=qa
export E2E_DYNAMODB_ENDPOINT=""
export E2E_AWS_REGION=us-east-1
export TF_WORKSPACE=qa

E2E_BFF_BASE_URL=$(TF_WORKSPACE=$TF_WORKSPACE terraform -chdir=experience-bff/terraform output -raw api_gateway_endpoint 2>/dev/null) || echo "⚠ Warning: failed to get BFF URL from terraform" >&2
E2E_SERIES_TABLE_NAME=$(TF_WORKSPACE=$TF_WORKSPACE terraform -chdir=series-catalog/terraform output -raw table_name 2>/dev/null) || E2E_SERIES_TABLE_NAME="series-catalog-${TF_WORKSPACE}"
E2E_MOVIE_TABLE_NAME=$(TF_WORKSPACE=$TF_WORKSPACE terraform -chdir=movie-catalog/terraform output -raw table_name 2>/dev/null) || E2E_MOVIE_TABLE_NAME="movie-catalog-${TF_WORKSPACE}"
E2E_TRACKING_TABLE_NAME=$(TF_WORKSPACE=$TF_WORKSPACE terraform -chdir=user-tracking/terraform output -raw table_name 2>/dev/null) || E2E_TRACKING_TABLE_NAME="user-tracking-${TF_WORKSPACE}"
E2E_GAME_TABLE_NAME=$(TF_WORKSPACE=$TF_WORKSPACE terraform -chdir=game-catalog/terraform output -raw table_name 2>/dev/null) || E2E_GAME_TABLE_NAME="game-catalog-${TF_WORKSPACE}"
E2E_SOCIAL_TABLE_NAME=$(TF_WORKSPACE=$TF_WORKSPACE terraform -chdir=social-context/terraform output -raw table_name 2>/dev/null) || E2E_SOCIAL_TABLE_NAME="social-context-${TF_WORKSPACE}"
E2E_AVATAR_BUCKET_NAME=$(TF_WORKSPACE=$TF_WORKSPACE terraform -chdir=social-context/terraform output -raw avatar_bucket_name 2>/dev/null) || {
  echo "⚠ Warning: failed to get avatar bucket from terraform" >&2
  E2E_AVATAR_BUCKET_NAME=""
}
E2E_AVATAR_PUBLIC_BASE_URL="https://${E2E_AVATAR_BUCKET_NAME}.s3.${E2E_AWS_REGION}.amazonaws.com"

export E2E_BFF_BASE_URL E2E_SERIES_TABLE_NAME E2E_MOVIE_TABLE_NAME E2E_GAME_TABLE_NAME E2E_TRACKING_TABLE_NAME E2E_SOCIAL_TABLE_NAME E2E_AVATAR_BUCKET_NAME E2E_AVATAR_PUBLIC_BASE_URL

export E2E_COGNITO_POOL_ID="${E2E_COGNITO_POOL_ID:?required}"
export E2E_COGNITO_CLIENT_ID="${E2E_COGNITO_CLIENT_ID:?required}"
export E2E_COGNITO_USERNAME="${E2E_COGNITO_USERNAME:?required}"
export E2E_COGNITO_PASSWORD="${E2E_COGNITO_PASSWORD:?required}"
