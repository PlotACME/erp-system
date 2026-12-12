#!/usr/bin/env bash
set -euo pipefail

root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$root"

npm --prefix web ci --include=dev
npm --prefix web run build

rm -rf internal/webassets/dist
cp -r web/dist internal/webassets/dist

mkdir -p bin
CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o bin/acme-erp ./cmd/server
