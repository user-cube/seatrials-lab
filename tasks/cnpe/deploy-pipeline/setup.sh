#!/bin/bash
# A repository with a page, the namespace that shows it, and three Tasks that nobody connected.
set -euo pipefail
# The repository shop.
dir=$(mktemp -d)
cd "$dir"
git init -q
echo '<h1>Winter sale</h1>' > index.html
git add .
git commit -qm 'First version'
git clone -q --bare . /srv/git/shop.git
cd /
rm -r "$dir"

git clone -q /srv/git/shop.git /tmp/shop
git -C /tmp/shop checkout -qb broken
echo 'Winter sale' > /tmp/shop/index.html
git -C /tmp/shop commit -qam 'Change the page'
git -C /tmp/shop push -q origin broken
rm -r /tmp/shop
kubectl create namespace shop
echo '<h1>Autumn sale</h1>' | kubectl create configmap page -n shop --from-file=index.html=/dev/stdin
kubectl create namespace ci
kubectl apply -f - <<'EOF'
apiVersion: v1
kind: PersistentVolume
metadata:
  name: ci
spec:
  capacity: {storage: 1Gi}
  accessModes: [ReadWriteOnce]
  storageClassName: ci
  hostPath: {path: /srv/ci, type: DirectoryOrCreate}
  nodeAffinity:
    required:
      nodeSelectorTerms:
        - matchExpressions: [{key: kubernetes.io/hostname, operator: In, values: [lab-w1]}]
---
apiVersion: v1
kind: PersistentVolumeClaim
metadata:
  name: source
  namespace: ci
spec:
  storageClassName: ci
  accessModes: [ReadWriteOnce]
  resources: {requests: {storage: 1Gi}}
---
apiVersion: v1
kind: ServiceAccount
metadata:
  name: release
  namespace: ci
---
apiVersion: tekton.dev/v1
kind: Task
metadata:
  name: clone
  namespace: ci
spec:
  description: Puts one branch of the repository in the workspace.
  params:
    - name: branch
  workspaces:
    - name: source
  steps:
    - name: clone
      image: alpine/git:v2.56.1
      script: |
        #!/bin/sh
        set -e
        cd "$(workspaces.source.path)"
        find . -mindepth 1 -delete
        git clone -q --depth 1 --branch "$(params.branch)" http://git.platform/shop.git .
---
apiVersion: tekton.dev/v1
kind: Task
metadata:
  name: test
  namespace: ci
spec:
  description: Tests the page that is in the workspace.
  workspaces:
    - name: source
  steps:
    - name: test
      image: busybox:1.37
      script: |
        #!/bin/sh
        cd "$(workspaces.source.path)"
        grep -q '<h1>' index.html || { echo 'The page has no title'; exit 1; }
---
apiVersion: tekton.dev/v1
kind: Task
metadata:
  name: deploy
  namespace: ci
spec:
  description: Puts the page of the workspace in the ConfigMap page of the namespace shop.
  workspaces:
    - name: source
  steps:
    - name: deploy
      image: alpine/kubectl:1.37.4
      script: |
        #!/bin/sh
        set -e
        kubectl create configmap page -n shop --from-file="$(workspaces.source.path)/index.html" --dry-run=client -o yaml > /tmp/page.yaml
        kubectl replace -f /tmp/page.yaml
EOF
