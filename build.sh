#!/usr/bin/env bash
# Compila EC2 Manager (GUI Fyne, richiede CGO).
#
#   ./build.sh           build in Docker: dist/ec2manager-linux-amd64 e dist/ec2manager-windows-amd64.exe
#                        (serve solo Docker, nessuna libreria da installare sul sistema)
#   ./build.sh --native  build per il sistema corrente con il compilatore C locale
#                        (Linux: gcc + libgl1-mesa-dev xorg-dev; Windows: gcc MinGW; macOS: Xcode CLT)
#
# macOS non si può cross-compilare da Linux/Windows: su Mac usa --native.

set -euo pipefail
cd "$(dirname "$0")"

APP=ec2manager
IMAGE=ec2manager-build

if [ "${1:-}" = "--native" ]; then
  export CGO_ENABLED=1
  os="$(go env GOOS)" arch="$(go env GOARCH)"
  out="dist/${APP}-${os}-${arch}"
  ldflags="-s -w"
  if [ "$os" = windows ]; then
    out="${out}.exe"
    ldflags="${ldflags} -H windowsgui"
  fi

  echo "==> Verifiche..."
  go vet ./...
  go test ./...

  echo "==> Build ${os}/${arch}..."
  mkdir -p dist
  go build -trimpath -ldflags="$ldflags" -o "$out" .
  echo ""
  echo "Build completato: ${out}"
  exit 0
fi

command -v docker >/dev/null || {
  echo "Docker non trovato: installalo oppure usa ./build.sh --native" >&2
  exit 1
}

echo "==> Immagine di build..."
docker build -q -t "$IMAGE" -f build.Dockerfile . >/dev/null

echo "==> Verifiche e build in Docker..."
mkdir -p dist
# Le cache di Go restano in un volume Docker, così le build successive sono veloci.
# -p=1 e GOGC bassi: il pacchetto EC2 dell'SDK è enorme e la VM di Docker può avere poca RAM.
docker run --rm \
  -e GOCACHE=/cache/build -e GOMODCACHE=/cache/mod \
  -e GOFLAGS=-p=1 -e GOGC=20 \
  -v "${APP}-gocache:/cache" \
  -v "$PWD:/src" -w /src \
  "$IMAGE" bash -euc "
    export CGO_ENABLED=1
    go vet ./...
    go test ./...
    echo '    dist/${APP}-linux-amd64'
    go build -trimpath -ldflags='-s -w' -o dist/${APP}-linux-amd64 .
    echo '    dist/${APP}-windows-amd64.exe'
    GOOS=windows GOARCH=amd64 CC=x86_64-w64-mingw32-gcc \
      go build -trimpath -ldflags='-s -w -H windowsgui' -o dist/${APP}-windows-amd64.exe .
    chown -R $(id -u):$(id -g) dist
  "

echo ""
echo "Build completato in dist/"
