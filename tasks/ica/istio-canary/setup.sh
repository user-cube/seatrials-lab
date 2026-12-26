#!/bin/bash
# The older Istio with a revision, two namespaces that use it, and the newer istioctl.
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
    global:
      proxy:
        resources:
          requests:
            cpu: 10m
            memory: 40Mi
EOF
old=1.30.10
case $arch in
  amd64) sum=0f5393155b34c852df437388c45b62b99b3bf3c9cbf0b95163e8f9e528c1b754 ;;
  arm64) sum=111c6546602cb865ecc8b18b3b0d22881ff5137c28e4ae656f04cf69ed7e5ee9 ;;
esac
tmp=$(mktemp -d)
curl -fsSL -o "$tmp/istioctl.tgz" "https://github.com/istio/istio/releases/download/$old/istioctl-$old-linux-$arch.tar.gz"
echo "$sum  $tmp/istioctl.tgz" | sha256sum -c -
tar xzf "$tmp/istioctl.tgz" -C "$tmp" istioctl
"$tmp/istioctl" install -y --set profile=minimal --revision=1-30-10 -f /opt/small.yaml < /dev/null
rm -r "$tmp"
for app in shop/web shop/api bank/ledger; do
  kubectl create namespace "${app%/*}" --dry-run=client -o yaml | kubectl apply -f -
  kubectl label namespace "${app%/*}" istio.io/rev=1-30-10 --overwrite
  kubectl create deployment "${app#*/}" -n "${app%/*}" --image=nginx:alpine
  kubectl expose deployment "${app#*/}" -n "${app%/*}" --port=80
done
for app in shop/web shop/api bank/ledger; do
  kubectl rollout status "deployment/${app#*/}" -n "${app%/*}" --timeout=180s
done
