#!/usr/bin/env bash
set -euo pipefail

root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$root"

if [[ ! -x bin/acme-erp ]]; then
  echo "ACME-ERP has not been built yet. Run scripts/build.sh first." >&2
  exit 1
fi

exec ./bin/acme-erp
