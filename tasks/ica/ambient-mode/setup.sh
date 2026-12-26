#!/bin/bash
# The program istioctl, a file with small resources, and two applications without a mesh.
set -euo pipefail
version=1.31.6
arch=$(dpkg --print-architecture)
case $arch in
  amd64) sum=839e7d6eb069825c1c434f3c0e84f39e4173d61ab4830d18fa130f641be4e4b0 ;;
  arm64) sum=0c8e4ca6d93f9ebeab2aff21abffd32e0195b3b0c39fee34f89b9c329a8fffb6 ;;
esac
tmp=$(mktemp -d)
curl -fsSL -o "$tmp/istioctl.tgz" "https://github.com/istio/istio/releases/download/$version/istioctl-$version-linux-$arch.tar.gz"
echo "$sum  $tmp/istioctl.tgz" | sha256sum -c -
tar xzf "$tmp/istioctl.tgz" -C /usr/local/bin istioctl
rm -r "$tmp"
cat > /opt/small.yaml <<'EOF'
# Less memory and CPU than usual, so that Istio fits in the lab.
apiVersion: install.istio.io/v1alpha1
kind: IstioOperator
spec:
  values:
    pilot:
      resources:
        requests:
          cpu: 50m
          memory: 128Mi
    cni:
      resources:
        requests:
          cpu: 10m
          memory: 50Mi
    ztunnel:
      resources:
        requests:
          cpu: 20m
          memory: 64Mi
    global:
      proxy:
        resources:
          requests:
            cpu: 10m
            memory: 40Mi
EOF
kubectl create namespace bank
for app in web ledger; do
  kubectl create deployment $app -n bank --image=nginx:alpine
  kubectl expose deployment $app -n bank --port=80
done
for app in web ledger; do kubectl rollout status deployment/$app -n bank --timeout=180s; done
