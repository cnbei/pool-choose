#!/usr/bin/env bash
# Idempotent Cloud Agent bootstrap for the 周期股投资管理系统 (yuchi) repo.
# Prepares the Go 1.25 toolchain, backend Go modules, and frontend npm deps.
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
GO_VERSION="1.25.13"

# backend/go.mod requires Go >= 1.25. The default base image ships an older Go,
# so install 1.25 when the toolchain on PATH is missing or too old. When booting
# from a prepared snapshot/build this is already satisfied and becomes a no-op.
need_go() {
  command -v go >/dev/null 2>&1 || return 0
  local v major minor
  v="$(go env GOVERSION 2>/dev/null | sed 's/^go//')"
  [ -n "$v" ] || return 0
  major="${v%%.*}"
  minor="$(printf '%s' "$v" | cut -d. -f2)"
  if [ "$major" -gt 1 ]; then return 1; fi
  if [ "$major" -eq 1 ] && [ "$minor" -ge 25 ]; then return 1; fi
  return 0
}

if need_go; then
  echo "Installing Go ${GO_VERSION}..."
  curl -fsSL "https://go.dev/dl/go${GO_VERSION}.linux-amd64.tar.gz" -o /tmp/go.tgz
  sudo rm -rf /usr/local/go
  sudo tar -C /usr/local -xzf /tmp/go.tgz
  sudo ln -sf /usr/local/go/bin/go /usr/local/bin/go
  sudo ln -sf /usr/local/go/bin/gofmt /usr/local/bin/gofmt
  rm -f /tmp/go.tgz
fi

go version

echo "Downloading backend Go modules..."
cd "${ROOT}/backend"
go mod download

echo "Installing frontend npm dependencies..."
cd "${ROOT}/frontend"
npm ci

echo "Install complete."
