#!/bin/bash
# A manifest with three API versions that Kubernetes no longer has. In one of them, the fields changed too.
set -euo pipefail
kubectl create namespace legacy
kubectl create deployment web -n legacy --image=nginx:alpine --replicas=2
kubectl expose deployment web -n legacy --port=80
mkdir -p /opt/legacy
cat > /opt/legacy/app.yaml <<'EOF'
apiVersion: batch/v1beta1
kind: CronJob
metadata:
  name: report
  namespace: legacy
spec:
  schedule: "*/30 * * * *"
  jobTemplate:
    spec:
      template:
        spec:
          restartPolicy: OnFailure
          containers:
            - name: report
              image: busybox:1.37
              command: ["date"]
---
apiVersion: policy/v1beta1
kind: PodDisruptionBudget
metadata:
  name: web
  namespace: legacy
spec:
  minAvailable: 1
  selector:
    matchLabels:
      app: web
---
apiVersion: networking.k8s.io/v1beta1
kind: Ingress
metadata:
  name: web
  namespace: legacy
spec:
  rules:
    - host: legacy.example.com
      http:
        paths:
          - path: /
            backend:
              serviceName: web
              servicePort: 80
EOF
kubectl rollout status deployment/web -n legacy --timeout=180s
