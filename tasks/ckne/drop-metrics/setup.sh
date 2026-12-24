#!/bin/bash
# The program cilium, and no Calico.
set -euo pipefail
case $(dpkg --print-architecture) in
  amd64) name=cilium-linux-amd64 sum=b987ad0d195310d3fc96553aa7bcd41d1e97b64713ecdfee3eb48dd27e1ec7d7 ;;
  arm64) name=cilium-linux-arm64 sum=fa1bd66b407ec205e88746fc0b17590a247f255bf71bb9dfb0008b14d158f68d ;;
esac
tmp=$(mktemp -d)
curl -fsSL -o "$tmp/cilium.tgz" "https://github.com/cilium/cilium-cli/releases/download/v0.20.3/$name.tar.gz"
echo "$sum  $tmp/cilium.tgz" | sha256sum -c -
tar xzf "$tmp/cilium.tgz" -C /usr/local/bin cilium
rm -r "$tmp"
kubectl delete daemonset calico-node -n kube-system
kubectl delete deployment calico-kube-controllers -n kube-system
kubectl wait pod -n kube-system -l k8s-app=calico-node --for=delete --timeout=60s
