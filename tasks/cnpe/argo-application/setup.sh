#!/bin/bash
# A repository with an application that nobody has deployed yet.
set -euo pipefail
# The repository shop.
dir=$(mktemp -d)
cd "$dir"
git init -q
mkdir deploy
cat > deploy/web.yaml <<'EOF'
apiVersion: apps/v1
kind: Deployment
metadata:
  name: web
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
          ports:
            - containerPort: 80
EOF
cat > deploy/service.yaml <<'EOF'
apiVersion: v1
kind: Service
metadata:
  name: web
spec:
  selector:
    app: web
  ports:
    - port: 80
EOF
git add .
git commit -qm 'First version'
git clone -q --bare . /srv/git/shop.git
cd /
rm -r "$dir"
