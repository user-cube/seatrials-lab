#!/bin/bash
set -euo pipefail
kubectl apply -f - <<'EOF'
apiVersion: scheduling.k8s.io/v1
kind: PriorityClass
metadata:
  name: node-agent
value: 100000
---
apiVersion: apps/v1
kind: DaemonSet
metadata:
  name: agent
  namespace: monitoring
spec:
  selector:
    matchLabels:
      app: agent
  template:
    metadata:
      labels:
        app: agent
    spec:
      priorityClassName: node-agent
      tolerations:
        - key: node-role.kubernetes.io/control-plane
          operator: Exists
          effect: NoSchedule
      initContainers:
        - name: page
          image: busybox:1.37
          command: ["sh", "-c", "echo 'agent ready' > /work/index.html"]
          volumeMounts:
            - name: page
              mountPath: /work
      containers:
        - name: agent
          image: nginx:alpine
          ports:
            - containerPort: 80
          volumeMounts:
            - name: page
              mountPath: /usr/share/nginx/html
      volumes:
        - name: page
          emptyDir: {}
EOF
kubectl rollout status daemonset/agent -n monitoring --timeout=180s
