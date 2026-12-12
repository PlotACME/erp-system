#!/usr/bin/env bash
set -euo pipefail

root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$root"

unformatted="$(gofmt -l cmd internal)"
if [[ -n "$unformatted" ]]; then
  echo "The following Go files are not formatted:" >&2
  echo "$unformatted" >&2
  exit 1
fi

go vet ./...
npm --prefix web run check
