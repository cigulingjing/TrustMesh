#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "$0")/../.."

AUTHORIZATION_STORE="${AUTHORIZATION_STORE:-certs/development/authorization}"
FORCE_AUTHORIZATION_KEYS="${FORCE_AUTHORIZATION_KEYS:-0}"

force_flag=()
if [[ "$FORCE_AUTHORIZATION_KEYS" == "1" ]]; then
  force_flag=(--force)
fi

go run ./cmd/authorization-center init-keys \
  --store "$AUTHORIZATION_STORE" \
  "${force_flag[@]}"
