#!/bin/bash
# The command "kubectl argo rollouts".
set -euo pipefail
plugin=kubectl-argo-rollouts
arch=$(dpkg --print-architecture)
case $arch in
  amd64) sum=92df089d553c103842471212928b4f041619f0e6efbe86ebdf3f53298b6f41c6 ;;
  arm64) sum=e8eabd941bf3322368b94421afcfbedd4a1ea54330e242759a5d0ecc60892d7a ;;
esac
curl -fsSL -o /usr/local/bin/$plugin "https://github.com/argoproj/argo-rollouts/releases/download/v1.11.0/$plugin-linux-$arch"
echo "$sum  /usr/local/bin/$plugin" | sha256sum -c -
chmod 755 /usr/local/bin/$plugin
