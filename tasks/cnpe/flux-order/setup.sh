#!/bin/bash
# A repository with a type of object, and an application that uses it.
set -euo pipefail
# The repository fleet.
dir=$(mktemp -d)
cd "$dir"
git init -q
mkdir infrastructure apps
cat > infrastructure/crd.yaml <<'EOF'
apiVersion: apiextensions.k8s.io/v1
kind: CustomResourceDefinition
metadata:
  name: pages.shop.example.com
spec:
  group: shop.example.com
  scope: Namespaced
  names: {plural: pages, singular: page, kind: Page}
  versions:
    - name: v1
      served: true
      storage: true
      schema:
        openAPIV3Schema:
          type: object
          properties:
            spec:
              type: object
              properties:
                text: {type: string}
EOF
cat > infrastructure/namespace.yaml <<'EOF'
apiVersion: v1
kind: Namespace
metadata:
  name: shop
EOF
cat > apps/page.yaml <<'EOF'
apiVersion: shop.example.com/v1
kind: Page
metadata:
  name: home
  namespace: shop
spec:
  text: Welcome
EOF
cat > apps/web.yaml <<'EOF'
apiVersion: apps/v1
kind: Deployment
metadata:
  name: web
  namespace: shop
spec:
  replicas: 2
  selector:
    matchLabels:
      app: web
  template:
    metadata:
      labels:
        app: web
    spec:
      containers:
        - name: nginx
          image: nginx:alpine
EOF
cat > apps/old.yaml <<'EOF'
apiVersion: v1
kind: ConfigMap
metadata:
  name: old
  namespace: shop
data:
  note: Nobody uses this anymore
EOF
git add .
git commit -qm 'First version'
git clone -q --bare . /srv/git/fleet.git
cd /
rm -r "$dir"
