#!/bin/bash
# A pipeline that deploys any image, without a look at what is inside.
set -euo pipefail
kubectl create namespace shop
kubectl create deployment web -n shop --image=alpine:3.22.1 -- sleep infinity
kubectl patch deployment web -n shop -p '{"spec":{"template":{"spec":{"terminationGracePeriodSeconds":1}}}}'
kubectl create namespace ci
kubectl apply -f - <<'EOF'
apiVersion: v1
kind: PersistentVolume
metadata:
  name: ci
spec:
  capacity: {storage: 3Gi}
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
  name: reports
  namespace: ci
spec:
  storageClassName: ci
  accessModes: [ReadWriteOnce]
  resources: {requests: {storage: 3Gi}}
---
apiVersion: v1
kind: ServiceAccount
metadata:
  name: release
  namespace: ci
---
apiVersion: rbac.authorization.k8s.io/v1
kind: Role
metadata:
  name: release
  namespace: shop
rules:
  - {apiGroups: [apps], resources: [deployments], resourceNames: [web], verbs: [get, patch]}
---
apiVersion: rbac.authorization.k8s.io/v1
kind: RoleBinding
metadata:
  name: release
  namespace: shop
roleRef: {apiGroup: rbac.authorization.k8s.io, kind: Role, name: release}
subjects: [{kind: ServiceAccount, name: release, namespace: ci}]
---
apiVersion: tekton.dev/v1
kind: Task
metadata:
  name: deploy
  namespace: ci
spec:
  params: [{name: image}]
  steps:
    - name: deploy
      image: alpine/kubectl:1.37.4
      command: [kubectl]
      args: [set, image, deployment/web, -n, shop, "alpine=$(params.image)"]
---
apiVersion: tekton.dev/v1
kind: Pipeline
metadata:
  name: release
  namespace: ci
spec:
  params: [{name: image}]
  workspaces: [{name: reports}]
  tasks:
    - name: deploy
      taskRef: {name: deploy}
      params: [{name: image, value: $(params.image)}]
EOF
kubectl rollout status deployment/web -n shop --timeout=180s
