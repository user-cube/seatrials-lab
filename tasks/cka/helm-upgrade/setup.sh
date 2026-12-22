#!/bin/bash
# Installs Helm, and an older version of the application with two values of its own.
set -euo pipefail
version=v4.3.3
arch=$(dpkg --print-architecture)
case $arch in
  amd64) sum=6cdf79e68da335e67f615c89c9ff090ff4733dbfef5ee8fd5f93ffbdd7460656 ;;
  arm64) sum=4df87b2eb63600185b960efb3eb16524e4cc50a0165555943639fae4ca462637 ;;
esac
dir=$(mktemp -d)
curl -fsSL -o "$dir/helm.tar.gz" "https://get.helm.sh/helm-$version-linux-$arch.tar.gz"
echo "$sum  $dir/helm.tar.gz" | sha256sum -c -
tar -xzf "$dir/helm.tar.gz" -C "$dir"
install -m 755 "$dir/linux-$arch/helm" /usr/local/bin/helm
rm -r "$dir"
helm install portal podinfo --repo https://stefanprodan.github.io/podinfo --version 6.16.0 \
  --namespace web --create-namespace \
  --set-string ui.message='Welcome aboard' --set-string ui.color='#0b7285'
kubectl rollout status deployment/portal-podinfo -n web --timeout=180s
