#!/bin/bash
# The example application of Backstage, with its data in memory. Its address is http://localhost:7007, through
# kubectl port-forward. The configuration is in the ConfigMap backstage.
set -euo pipefail
kubectl create namespace backstage
kubectl create configmap backstage -n backstage --from-file=app-config.lab.yaml=/dev/stdin <<'EOF'
app:
  title: Backstage
  baseUrl: http://localhost:7007
backend:
  baseUrl: http://localhost:7007
  listen: ':7007'
  database:
    client: better-sqlite3
    connection: ':memory:'
auth:
  providers:
    guest:
      dangerouslyAllowOutsideDevelopment: true
catalog:
  locations:
    - type: file
      target: ./examples/entities.yaml
    - type: file
      target: ./examples/template/template.yaml
      rules:
        - allow: [Template]
    - type: file
      target: ./examples/org.yaml
      rules:
        - allow: [User, Group]
EOF
kubectl apply -f - <<'EOF'
apiVersion: apps/v1
kind: Deployment
metadata:
  name: backstage
  namespace: backstage
spec:
  selector:
    matchLabels: {app: backstage}
  template:
    metadata:
      labels: {app: backstage}
    spec:
      containers:
        - name: backstage
          image: ghcr.io/backstage/backstage:1.55.2
          args: [node, packages/backend, --config, app-config.yaml, --config, /config/app-config.lab.yaml]
          ports: [{name: http, containerPort: 7007}]
          readinessProbe: {httpGet: {path: /.backstage/health/v1/readiness, port: http}}
          volumeMounts: [{name: config, mountPath: /config}]
      volumes: [{name: config, configMap: {name: backstage}}]
---
apiVersion: v1
kind: Service
metadata:
  name: backstage
  namespace: backstage
spec:
  selector: {app: backstage}
  ports:
    - {name: http, port: 7007, targetPort: http}
EOF
