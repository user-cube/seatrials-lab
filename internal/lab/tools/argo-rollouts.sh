#!/bin/bash
# Argo Rollouts.
set -euo pipefail
file=$(mktemp)
curl -fsSL -o "$file" https://github.com/argoproj/argo-rollouts/releases/download/v1.11.0/install.yaml
echo "8ba1b15e22b4d1a38b12893af295fa803a925ac456aac8dda97f7149fdddcffc  $file" | sha256sum -c -
kubectl create namespace argo-rollouts
kubectl apply --server-side -n argo-rollouts -f "$file" > /dev/null
rm "$file"
