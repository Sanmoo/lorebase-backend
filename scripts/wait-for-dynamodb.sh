#!/bin/bash
set -e
ENDPOINT="${1:-http://localhost:8000}"
MAX_RETRIES=30
for i in $(seq 1 $MAX_RETRIES); do
  if aws dynamodb list-tables --endpoint-url "$ENDPOINT" --region us-east-1 >/dev/null 2>&1; then
    exit 0
  fi
  sleep 1
done
echo "DynamoDB did not start within ${MAX_RETRIES}s at $ENDPOINT" >&2
exit 1
