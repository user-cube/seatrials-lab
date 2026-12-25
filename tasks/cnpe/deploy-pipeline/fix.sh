#!/bin/bash
set -euo pipefail
kubectl apply -f - <<'EOF'
apiVersion: tekton.dev/v1
kind: Pipeline
metadata:
  name: release
  namespace: ci
spec:
  params:
    - name: branch
      default: main
  workspaces:
    - name: source
  tasks:
    - name: clone
      taskRef:
        name: clone
      params:
        - name: branch
          value: $(params.branch)
      workspaces:
        - name: source
    - name: test
      runAfter: [clone]
      taskRef:
        name: test
      workspaces:
        - name: source
    - name: deploy
      runAfter: [test]
      taskRef:
        name: deploy
      workspaces:
        - name: source
---
apiVersion: rbac.authorization.k8s.io/v1
kind: Role
metadata:
  name: release
  namespace: shop
rules:
  - apiGroups: [""]
    resources: [configmaps]
    resourceNames: [page]
    verbs: [get, update]
---
apiVersion: rbac.authorization.k8s.io/v1
kind: RoleBinding
metadata:
  name: release
  namespace: shop
roleRef:
  apiGroup: rbac.authorization.k8s.io
  kind: Role
  name: release
subjects:
  - kind: ServiceAccount
    name: release
    namespace: ci
EOF
kubectl create -f - <<'EOF'
apiVersion: tekton.dev/v1
kind: PipelineRun
metadata:
  generateName: release-
  namespace: ci
spec:
  pipelineRef:
    name: release
  params:
    - name: branch
      value: main
  taskRunTemplate:
    serviceAccountName: release
  workspaces:
    - name: source
      persistentVolumeClaim:
        claimName: source
EOF
kubectl wait pipelinerun --all -n ci --for=jsonpath='{.status.conditions[0].status}'=True --timeout=240s
cat <<'EOF' | sed 's/value: main/value: broken/; s/generateName: release-/name: broken/' | kubectl create -f -
apiVersion: tekton.dev/v1
kind: PipelineRun
metadata:
  generateName: release-
  namespace: ci
spec:
  pipelineRef:
    name: release
  params:
    - name: branch
      value: main
  taskRunTemplate:
    serviceAccountName: release
  workspaces:
    - name: source
      persistentVolumeClaim:
        claimName: source
EOF
kubectl wait pipelinerun broken -n ci --for=jsonpath='{.status.conditions[0].status}'=False --timeout=240s
