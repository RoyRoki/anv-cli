#!/bin/sh
set -eu
cd "$(dirname "$0")/.."
for target in darwin/arm64 darwin/amd64 linux/arm64 linux/amd64 windows/arm64 windows/amd64; do
  os=${target%/*}
  arch=${target#*/}
  mkdir -p "npm/dist/$os-$arch"
  name=anv
  if [ "$os" = windows ]; then name=anv.exe; fi
  GOOS=$os GOARCH=$arch CGO_ENABLED=0 go build -trimpath -ldflags='-s -w' -o "npm/dist/$os-$arch/$name" .
done
