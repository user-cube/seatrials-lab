#!/bin/bash
# The program argo, for the workflows.
set -euo pipefail
arch=$(dpkg --print-architecture)
case $arch in
  amd64) sum=a7932add1d2b5b6f709fb0ac295a9759aab801efe4222ff3cfe53ffbaee7e28e ;;
  arm64) sum=90a2a80bb11613577e2a992b0f819de88646549d26ef6f8fffa0f72f64b1cf26 ;;
esac
file=$(mktemp)
curl -fsSL -o "$file" "https://github.com/argoproj/argo-workflows/releases/download/v4.1.8/argo-linux-$arch.gz"
echo "$sum  $file" | sha256sum -c -
gunzip -c < "$file" > /usr/local/bin/argo
rm "$file"
chmod 755 /usr/local/bin/argo
