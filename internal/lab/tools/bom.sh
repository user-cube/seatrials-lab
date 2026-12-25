#!/bin/bash
# The program bom, which writes the list of what an image has.
set -euo pipefail
arch=$(dpkg --print-architecture)
case $arch in
  amd64) sum=cafd00b75a8df860fec54d19b9e24fb48556c0848d0abf9e40cd2eabb11a8710 ;;
  arm64) sum=921ad8ecd43b79b6f33122a6e85cb2a663e47b54007f08aceaf4e844a9c007cd ;;
esac
curl -fsSL -o /usr/local/bin/bom "https://github.com/kubernetes-sigs/bom/releases/download/v0.8.0/bom-$arch-linux"
echo "$sum  /usr/local/bin/bom" | sha256sum -c -
chmod 755 /usr/local/bin/bom
