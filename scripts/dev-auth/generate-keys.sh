#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
KEY_NAME="local-dev"
PRIVATE_KEY="${SCRIPT_DIR}/${KEY_NAME}.pem"
PUBLIC_KEY="${SCRIPT_DIR}/${KEY_NAME}.pub"

if [[ -f "$PRIVATE_KEY" && -f "$PUBLIC_KEY" ]]; then
    echo "Keys already exist."
    exit 0
fi

echo "Generating RSA keypair for local JWT dev mode..."
openssl genrsa -out "$PRIVATE_KEY" 2048
openssl rsa -in "$PRIVATE_KEY" -pubout -out "$PUBLIC_KEY"
echo "Done."
echo "Private key: $PRIVATE_KEY"
echo "Public key:  $PUBLIC_KEY"
