#!/bin/sh
set -e

# Run from the repository root so the built UI (web/dist) is found.
cd "$(dirname "$0")/.."

# Build the server if it has not been built yet. The port, static root and
# JWT secret are read from the environment by the binary itself.
if [ ! -x bin/acme-erp ]; then
  mkdir -p bin
  go build -o bin/acme-erp .
fi

exec bin/acme-erp
