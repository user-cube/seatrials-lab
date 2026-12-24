#!/bin/bash
# Istio with less memory than usual, so that it fits in the lab, and three applications outside the mesh.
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
for app in bank/web bank/ledger outside/client; do
  kubectl create namespace "${app%/*}" --dry-run=client -o yaml | kubectl apply -f -
  kubectl create deployment "${app#*/}" -n "${app%/*}" --image=nginx:alpine
  kubectl expose deployment "${app#*/}" -n "${app%/*}" --port=80
done
istioctl install -y --set profile=minimal \
  --set values.pilot.resources.requests.cpu=50m --set values.pilot.resources.requests.memory=128Mi \
  --set values.global.proxy.resources.requests.cpu=10m --set values.global.proxy.resources.requests.memory=40Mi < /dev/null
for app in bank/web bank/ledger outside/client; do
  kubectl rollout status "deployment/${app#*/}" -n "${app%/*}" --timeout=120s
done
