#!/bin/bash
set -euo pipefail
kubectl apply -f - <<'EOF'
apiVersion: tekton.dev/v1
kind: Task
metadata:
  name: scan
  namespace: ci
spec:
  params:
    - name: image
  workspaces:
    - name: reports
  steps:
    - name: sbom
      image: aquasec/trivy:0.77.0
      command: [trivy]
      args:
        - image
        - --cache-dir=$(workspaces.reports.path)/cache
        - --format=cyclonedx
        - --output=$(workspaces.reports.path)/sbom.json
        - $(params.image)
    - name: vulnerabilities
      image: aquasec/trivy:0.77.0
      command: [trivy]
      args:
        - image
        - --cache-dir=$(workspaces.reports.path)/cache
        - --scanners=vuln
        - --severity=CRITICAL
        - --exit-code=1
        - $(params.image)
---
apiVersion: tekton.dev/v1
kind: Pipeline
metadata:
  name: release
  namespace: ci
spec:
  params:
    - name: image
  workspaces:
    - name: reports
  tasks:
    - name: scan
      taskRef:
        name: scan
      params:
        - name: image
          value: $(params.image)
      workspaces:
        - name: reports
    - name: deploy
      runAfter: [scan]
      taskRef:
        name: deploy
      params:
        - name: image
          value: $(params.image)
EOF
kubectl create -f - <<'EOF'
apiVersion: tekton.dev/v1
kind: PipelineRun
metadata:
  name: bad
  namespace: ci
spec:
  pipelineRef:
    name: release
  params:
    - name: image
      value: alpine:3.15.0
  taskRunTemplate:
    serviceAccountName: release
  workspaces:
    - name: reports
      persistentVolumeClaim:
        claimName: reports
EOF
kubectl wait pipelinerun/bad -n ci --for=jsonpath='{.status.conditions[0].status}'=False --timeout=600s
kubectl create -f - <<'EOF'
apiVersion: tekton.dev/v1
kind: PipelineRun
metadata:
  name: good
  namespace: ci
spec:
  pipelineRef:
    name: release
  params:
    - name: image
      value: alpine:3.23
  taskRunTemplate:
    serviceAccountName: release
  workspaces:
    - name: reports
      persistentVolumeClaim:
        claimName: reports
EOF
kubectl wait pipelinerun/good -n ci --for=jsonpath='{.status.conditions[0].status}'=True --timeout=600s
kubectl rollout status deployment/web -n shop --timeout=120s
