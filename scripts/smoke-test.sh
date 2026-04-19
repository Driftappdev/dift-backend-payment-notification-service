#!/usr/bin/env bash
set -euo pipefail

echo "[smoke] start"
if [[ -f VERSION ]]; then
  echo "[smoke] version=$(cat VERSION)"
fi
go test ./...
echo "[smoke] ok"
