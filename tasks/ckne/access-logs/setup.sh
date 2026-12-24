#!/bin/bash
# Istio with no access logs, and two applications.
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
istioctl install -y --set profile=minimal \
  --set values.pilot.resources.requests.cpu=50m --set values.pilot.resources.requests.memory=128Mi \
  --set values.global.proxy.resources.requests.cpu=10m --set values.global.proxy.resources.requests.memory=40Mi < /dev/null
kubectl create namespace shop
kubectl label namespace shop istio-injection=enabled
# One path of the API, not always the same, gives an error.
names=(prices stock reviews offers orders)
broken=${names[RANDOM % 5]}
kubectl create configmap api -n shop --from-file=default.conf=/dev/stdin <<EOF
access_log off;
error_log /dev/null;
server {
  listen 80;
  location / { return 200 "ok\\n"; }
  location /v1/$broken { return 500; }
}
EOF
kubectl create deployment api -n shop --image=nginx:alpine --dry-run=client -o json |
  jq '.spec.template.spec.volumes = [{name: "conf", configMap: {name: "api"}}] | .spec.template.spec.containers[0].volumeMounts = [{name: "conf", mountPath: "/etc/nginx/conf.d"}]' |
  kubectl apply -f -
kubectl expose deployment api -n shop --port=80
kubectl create deployment web -n shop --image=nginx:alpine --dry-run=client -o json |
  jq '.spec.template.spec.containers[0].command = ["sh", "-c", "while true; do for p in prices stock reviews offers orders; do curl -s -o /dev/null http://api/v1/$p; sleep 1; done; done"]' |
  kubectl apply -f -
for name in api web; do kubectl rollout status deployment/$name -n shop --timeout=180s; done
