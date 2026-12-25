#!/bin/bash
set -euo pipefail
kubectl apply -f - <<'EOF'
apiVersion: argoproj.io/v1alpha1
kind: ApplicationSet
metadata:
  name: shop
  namespace: argocd
spec:
  goTemplate: true
  goTemplateOptions: [missingkey=error]
  generators:
    - git:
        repoURL: http://git.platform/shop.git
        revision: main
        requeueAfterSeconds: 20
        directories:
          - path: environments/*
  template:
    metadata:
      name: shop-{{ .path.basename }}
    spec:
      project: default
      source:
        repoURL: http://git.platform/shop.git
        targetRevision: main
        path: '{{ .path.path }}'
      destination:
        server: https://kubernetes.default.svc
        namespace: shop-{{ .path.basename }}
      syncPolicy:
        automated:
          prune: true
          selfHeal: true
        syncOptions:
          - CreateNamespace=true
EOF
dir=$(mktemp -d)
git clone -q http://git.platform/shop.git "$dir"
cd "$dir"
cp -R environments/dev environments/test
git add environments/test
git commit -qm 'Add the environment test'
git push -q
for _ in $(seq 60); do kubectl get application shop-test -n argocd >/dev/null 2>&1 && break; sleep 3; done
kubectl wait application --all -n argocd --for=jsonpath='{.status.health.status}'=Healthy --timeout=180s
