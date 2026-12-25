#!/bin/bash
# The program istioctl.
set -euo pipefail
version=1.32.2
arch=$(dpkg --print-architecture)
case $arch in
  amd64) sum=c227513cc33f90c84c303d50642eee987c3a9081a1a07ed8a989625503abc9e1 ;;
  arm64) sum=6c264cd9f87c89d41caedaa42b36159ceebe7d41d8110ff140779311042258db ;;
esac
tmp=$(mktemp -d)
curl -fsSL -o "$tmp/istioctl.tgz" "https://github.com/istio/istio/releases/download/$version/istioctl-$version-linux-$arch.tar.gz"
echo "$sum  $tmp/istioctl.tgz" | sha256sum -c -
tar xzf "$tmp/istioctl.tgz" -C /usr/local/bin istioctl
rm -r "$tmp"
