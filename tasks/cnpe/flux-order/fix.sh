#!/bin/bash
set -euo pipefail
kubectl apply -f - <<'EOF'
apiVersion: source.toolkit.fluxcd.io/v1
kind: GitRepository
metadata:
  name: fleet
  namespace: flux-system
spec:
  interval: 30s
  url: http://git.platform/fleet.git
  ref:
    branch: main
---
apiVersion: kustomize.toolkit.fluxcd.io/v1
kind: Kustomization
metadata:
  name: infrastructure
  namespace: flux-system
spec:
  interval: 1m
  retryInterval: 15s
  path: ./infrastructure
  prune: true
  wait: true
  sourceRef:
    kind: GitRepository
    name: fleet
---
apiVersion: kustomize.toolkit.fluxcd.io/v1
kind: Kustomization
metadata:
  name: apps
  namespace: flux-system
spec:
  interval: 1m
  retryInterval: 15s
  path: ./apps
  prune: true
  wait: true
  dependsOn:
    - name: infrastructure
  sourceRef:
    kind: GitRepository
    name: fleet
EOF
kubectl wait kustomization.kustomize.toolkit.fluxcd.io --all -n flux-system --for=condition=Ready --timeout=180s
dir=$(mktemp -d)
git clone -q http://git.platform/fleet.git "$dir"
cd "$dir"
git rm -q apps/old.yaml
git commit -qm 'Delete the ConfigMap old'
git push -q
flux reconcile kustomization apps --with-source
