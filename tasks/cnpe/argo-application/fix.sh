#!/bin/bash
set -euo pipefail
dir=$(mktemp -d)
git clone -q http://git.platform/shop.git "$dir"
cd "$dir"
sed -i 's/replicas: 2/replicas: 3/' deploy/web.yaml
git commit -qam 'Run 3 replicas of web'
git push -q
kubectl apply -f - <<'EOF'
apiVersion: argoproj.io/v1alpha1
kind: Application
metadata:
  name: shop
  namespace: argocd
spec:
  project: default
  source:
    repoURL: http://git.platform/shop.git
    targetRevision: main
    path: deploy
  destination:
    server: https://kubernetes.default.svc
    namespace: shop
  syncPolicy:
    automated:
      prune: true
      selfHeal: true
    syncOptions:
      - CreateNamespace=true
EOF
kubectl wait application/shop -n argocd --for=jsonpath='{.status.sync.status}'=Synced --timeout=120s
kubectl wait application/shop -n argocd --for=jsonpath='{.status.health.status}'=Healthy --timeout=120s
