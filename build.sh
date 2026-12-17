#!/usr/bin/env bash
# Compila ec2manager.exe (solo Windows: la GUI usa le API Win32 tramite walk).
# Prerequisiti: Go >= 1.26. Nessun gcc/CGO richiesto.
# Funziona da Git Bash su Windows e anche da Linux/macOS (cross-compilazione).

set -euo pipefail
cd "$(dirname "$0")"

export GOOS=windows GOARCH=amd64 CGO_ENABLED=0
APP=ec2manager

echo "==> Dipendenze..."
go mod tidy

echo "==> Manifest -> rsrc.syso..."
# rsrc va compilato ed eseguito per l'host, non per windows: con GOOS=windows
# "go generate" produrrebbe rsrc.exe, non eseguibile in cross-compilazione.
GOOS="$(go env GOHOSTOS)" GOARCH="$(go env GOHOSTARCH)" \
  go run github.com/akavel/rsrc@v0.10.2 -arch amd64 -manifest ec2manager.manifest -o rsrc.syso

echo "==> Verifiche..."
go vet ./...
if [ "$(go env GOHOSTOS)" = "windows" ]; then
  go test ./...
else
  GOOS="$(go env GOHOSTOS)" GOARCH="$(go env GOHOSTARCH)" go test ./...
fi

echo "==> Build Windows (amd64)..."
go build -trimpath -ldflags="-s -w -H windowsgui" -o "${APP}.exe" .

echo ""
echo "Build completato: ${APP}.exe"
