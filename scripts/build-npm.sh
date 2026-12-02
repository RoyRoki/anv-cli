#!/bin/sh
set -eu
cd "$(dirname "$0")/.."
for target in darwin/arm64 darwin/amd64 linux/arm64 linux/amd64; do
  os=${target%/*}
  arch=${target#*/}
  mkdir -p "npm/dist/$os-$arch"
  GOOS=$os GOARCH=$arch CGO_ENABLED=0 go build -trimpath -ldflags='-s -w' -o "npm/dist/$os-$arch/anv" .
done
