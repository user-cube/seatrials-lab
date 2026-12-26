#!/bin/bash
set -euo pipefail
kubectl apply -f - <<'EOF'
apiVersion: v1
kind: ResourceQuota
metadata:
  name: compute
  namespace: blue
spec:
  hard:
    requests.cpu: "1"
    requests.memory: 1Gi
---
apiVersion: v1
kind: ResourceQuota
metadata:
  name: important
  namespace: blue
spec:
  hard:
    pods: "2"
  scopeSelector:
    matchExpressions:
      - scopeName: PriorityClass
        operator: In
        values: [important]
---
apiVersion: v1
kind: LimitRange
metadata:
  name: defaults
  namespace: blue
spec:
  limits:
    - type: Container
      defaultRequest:
        cpu: 50m
        memory: 64Mi
---
apiVersion: networking.k8s.io/v1
kind: NetworkPolicy
metadata:
  name: tenant
  namespace: blue
spec:
  podSelector: {}
  policyTypes: [Ingress]
  ingress:
    - from:
        - podSelector: {}
        - namespaceSelector:
            matchLabels:
              kubernetes.io/metadata.name: monitoring
EOF
kubectl create rolebinding team-blue -n blue --clusterrole=edit --group=team-blue
sleep 5
