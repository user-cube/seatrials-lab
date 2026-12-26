#!/bin/bash
# A repository with one base, and a folder for each environment.
set -euo pipefail
# The repository shop.
dir=$(mktemp -d)
cd "$dir"
git init -q
mkdir -p base environments/{dev,staging,production}
cat > base/web.yaml <<'EOF'
apiVersion: apps/v1
kind: Deployment
metadata:
  name: web
spec:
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
echo 'resources: [web.yaml]' > base/kustomization.yaml
for e in dev:1 staging:1 production:2; do
  cat > environments/${e%:*}/kustomization.yaml <<EOF
resources: [../../base]
replicas:
  - name: web
    count: ${e#*:}
EOF
done
git add .
git commit -qm 'First version'
git clone -q --bare . /srv/git/shop.git
cd /
rm -r "$dir"
