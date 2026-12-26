#!/bin/bash
# The program argocd.
set -euo pipefail
arch=$(dpkg --print-architecture)
case $arch in
  amd64) sum=ba0626c66c1edb9f2e0b19ed3bae641c9994c915abb586e3ff226a58bd19034b ;;
  arm64) sum=073bd0bb7efd6c3d095aeed40b251e59146cec8cb29b75131a343c9679864bc4 ;;
esac
curl -fsSL -o /usr/local/bin/argocd "https://github.com/argoproj/argo-cd/releases/download/v3.6.7/argocd-linux-$arch"
echo "$sum  /usr/local/bin/argocd" | sha256sum -c -
chmod 755 /usr/local/bin/argocd
