#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "$0")/../.."

PKI_STORE="${PKI_STORE:-certs/development}"

go run ./cmd/identity-center init-ca --store "$PKI_STORE" "$@"
