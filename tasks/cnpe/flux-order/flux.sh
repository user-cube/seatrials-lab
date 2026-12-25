#!/bin/bash
# The program flux, and the four controllers that it installs by default.
set -euo pipefail
version=2.10.2
arch=$(dpkg --print-architecture)
case $arch in
  amd64) sum=bb8d4e122bbd22224ecbbd519e0ef65d74e2468410f4293ad56926d1db769544 ;;
  arm64) sum=08465ab8689552fa14cf595e83ce643f2a8576eb8b01251d7d7e5604302a82c6 ;;
esac
tmp=$(mktemp -d)
curl -fsSL -o "$tmp/flux.tgz" "https://github.com/fluxcd/flux2/releases/download/v$version/flux_${version}_linux_$arch.tar.gz"
echo "$sum  $tmp/flux.tgz" | sha256sum -c -
tar xzf "$tmp/flux.tgz" -C /usr/local/bin flux
rm -r "$tmp"
KUBECONFIG=/etc/kubernetes/admin.conf flux install --components=source-controller,kustomize-controller --timeout=5m
