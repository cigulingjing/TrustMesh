#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "$0")/../.."

AUTHORIZATION_STORE="${AUTHORIZATION_STORE:-certs/development/authorization}"
AUTHORIZATION_PUBLIC_KEY_OUT="${AUTHORIZATION_PUBLIC_KEY_OUT:-}"

out_flag=()
if [[ "$AUTHORIZATION_PUBLIC_KEY_OUT" != "" ]]; then
  out_flag=(--out "$AUTHORIZATION_PUBLIC_KEY_OUT")
fi

go run ./cmd/authorization-center public-key \
  --store "$AUTHORIZATION_STORE" \
  "${out_flag[@]}"
