#!/bin/bash
# Builds the installers. Put wagnerpad.bin and wagnerpad.prx into installer/files/ first.
set -e
cd "$(dirname "$0")"
mkdir -p ../dist
for t in windows/amd64 darwin/arm64 darwin/amd64 linux/amd64 linux/arm64; do
  os=${t%/*}; ar=${t#*/}; ext=""; [ "$os" = windows ] && ext=".exe"
  GOOS=$os GOARCH=$ar CGO_ENABLED=0 go build -trimpath -ldflags "-s -w" -o "../dist/WagnerPad-Installer-$os-$ar$ext" .
done
ls -la ../dist
