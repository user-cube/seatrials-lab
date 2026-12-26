#!/bin/bash
# Crossplane with two functions, and a type that has no Composition yet.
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
helm install crossplane crossplane --repo https://charts.crossplane.io/stable --version 2.5.0 -n crossplane-system --create-namespace \
  --set 'provider.defaultActivations=null' --set resourcesCrossplane.requests.memory=128Mi --set resourcesRBACManager.requests.memory=64Mi --wait --timeout 5m
kubectl wait --for=condition=Established crd/functions.pkg.crossplane.io crd/compositeresourcedefinitions.apiextensions.crossplane.io --timeout=120s
kubectl apply -f - <<'EOF'
apiVersion: pkg.crossplane.io/v1
kind: Function
metadata:
  name: patch-and-transform
spec:
  package: xpkg.crossplane.io/crossplane-contrib/function-patch-and-transform:v0.11.4
---
apiVersion: pkg.crossplane.io/v1
kind: Function
metadata:
  name: auto-ready
spec:
  package: xpkg.crossplane.io/crossplane-contrib/function-auto-ready:v0.7.6
---
apiVersion: apiextensions.crossplane.io/v2
kind: CompositeResourceDefinition
metadata:
  name: webapps.platform.example.com
spec:
  scope: Namespaced
  group: platform.example.com
  names:
    kind: WebApp
    plural: webapps
  versions:
    - name: v1
      served: true
      referenceable: true
      schema:
        openAPIV3Schema:
          type: object
          properties:
            spec:
              type: object
              required: [image]
              properties:
                image: {type: string}
                size: {type: string, enum: [small, large], default: small}
            status:
              type: object
              properties:
                address: {type: string}
EOF
kubectl create namespace shop
kubectl wait --for=condition=Healthy function --all --timeout=300s
kubectl wait --for=condition=Established compositeresourcedefinition/webapps.platform.example.com --timeout=120s
