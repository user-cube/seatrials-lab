#!/bin/bash
# Three applications in Argo CD, and each one has a different problem.
set -euo pipefail
# The repository shop.
dir=$(mktemp -d)
cd "$dir"
git init -q
mkdir -p cart
cat > cart/app.yaml <<'EOF'
apiVersion: apps/v1
kind: Deployment
metadata:
  name: cart
spec:
  selector:
    matchLabels:
      app: cart
  template:
    metadata:
      labels:
        app: cart
    spec:
      containers:
        - name: nginx
          image: nginx:alpine
EOF
mkdir -p catalog
cat > catalog/app.yaml <<'EOF'
apiVersion: apps/v1
kind: Deployment
metadata:
  name: catalog
spec:
  selector:
    matchLabels:
      app: catalog
  template:
    metadata:
      labels:
        app: catalog
    spec:
      containers:
        - name: nginx
          image: nginx:alpine-current
EOF
mkdir -p reports
cat > reports/app.yaml <<'EOF'
apiVersion: apps/v1
kind: Deployment
metadata:
  name: reports
spec:
  selector:
    matchLabels:
      app: reports
  template:
    metadata:
      labels:
        app: reports
    spec:
      containers:
        - name: nginx
          image: nginx:alpine
---
apiVersion: batch/v1
kind: CronJob
metadata:
  name: reports
spec:
  schedule: "0 6 * * *"
  jobTemplate:
    spec:
      template:
        spec:
          restartPolicy: Never
          containers:
            - name: report
              image: busybox:1.37
              command: [date]
EOF
git add .
git commit -qm 'First version'
git clone -q --bare . /srv/git/shop.git
cd /
rm -r "$dir"
kubectl create namespace shop
kubectl apply -f - <<'EOF'
apiVersion: argoproj.io/v1alpha1
kind: AppProject
metadata:
  name: shop
  namespace: argocd
spec:
  sourceRepos: [http://git.platform/shop.git]
  destinations: [{server: https://kubernetes.default.svc, namespace: shop}]
  clusterResourceWhitelist: []
  namespaceResourceWhitelist:
    - {group: apps, kind: Deployment}
---
apiVersion: argoproj.io/v1alpha1
kind: Application
metadata:
  name: cart
  namespace: argocd
spec:
  project: shop
  source: {repoURL: http://git.platform/shop.git, targetRevision: main, path: carts}
  destination: {server: https://kubernetes.default.svc, namespace: shop}
  syncPolicy:
    automated: {prune: true, selfHeal: true}
    retry: {limit: -1, backoff: {duration: 10s, factor: 1, maxDuration: 10s}}
---
apiVersion: argoproj.io/v1alpha1
kind: Application
metadata:
  name: catalog
  namespace: argocd
spec:
  project: shop
  source: {repoURL: http://git.platform/shop.git, targetRevision: main, path: catalog}
  destination: {server: https://kubernetes.default.svc, namespace: shop}
  syncPolicy:
    automated: {prune: true, selfHeal: true}
    retry: {limit: -1, backoff: {duration: 10s, factor: 1, maxDuration: 10s}}
---
apiVersion: argoproj.io/v1alpha1
kind: Application
metadata:
  name: reports
  namespace: argocd
spec:
  project: shop
  source: {repoURL: http://git.platform/shop.git, targetRevision: main, path: reports}
  destination: {server: https://kubernetes.default.svc, namespace: shop}
  syncPolicy:
    automated: {prune: true, selfHeal: true}
    retry: {limit: -1, backoff: {duration: 10s, factor: 1, maxDuration: 10s}}
EOF
sleep 20
