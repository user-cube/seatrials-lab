#!/bin/bash
# Istio with less memory than usual, and three applications in the mesh.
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
# With the normal 45 seconds, a connection that is already open would keep the old rules for too long.
istioctl install -y --set profile=minimal \
  --set meshConfig.defaultConfig.drainDuration=5s \
  --set values.pilot.resources.requests.cpu=50m --set values.pilot.resources.requests.memory=128Mi \
  --set values.global.proxy.resources.requests.cpu=10m --set values.global.proxy.resources.requests.memory=40Mi < /dev/null
kubectl create namespace bank
kubectl label namespace bank istio-injection=enabled
for app in web batch ledger; do
  kubectl create serviceaccount $app -n bank
  kubectl create deployment $app -n bank --image=nginx:alpine --dry-run=client -o json |
    jq --arg app $app '.spec.template.spec.serviceAccountName = $app' | kubectl apply -f -
  kubectl expose deployment $app -n bank --port=80
done
for app in web batch ledger; do kubectl rollout status deployment/$app -n bank --timeout=180s; done
