#!/bin/bash
# Helm, the values that make Istio fit in the lab, and an application without a mesh.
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
cat > /opt/istiod-values.yaml <<'EOF'
# Less memory and CPU than usual, so that Istio fits in the lab.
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
kubectl create namespace shop
for app in web api; do
  kubectl create deployment $app -n shop --image=nginx:alpine
  kubectl expose deployment $app -n shop --port=80
done
for app in web api; do kubectl rollout status deployment/$app -n shop --timeout=180s; done
