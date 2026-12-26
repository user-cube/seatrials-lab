#!/bin/bash
# Argo CD with its page, in the port 30443 of every node.
set -euo pipefail
version=v3.6.7
file=$(mktemp)
curl -fsSL -o "$file" "https://raw.githubusercontent.com/argoproj/argo-cd/$version/manifests/install.yaml"
echo "d66136c93d0bb5af563e5dc784dfdf1276e13a2e2dbcd559454c84ebebcfbb04  $file" | sha256sum -c -
kubectl create namespace argocd
kubectl apply --server-side -n argocd -f "$file" > /dev/null
rm "$file"
kubectl patch service argocd-server -n argocd -p '{"spec":{"type":"NodePort","ports":[{"port":443,"nodePort":30443}]}}'
kubectl rollout status deployment/argocd-server -n argocd --timeout=300s
