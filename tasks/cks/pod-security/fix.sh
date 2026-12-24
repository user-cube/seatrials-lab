#!/bin/bash
set -euo pipefail
kubectl label namespace payments pod-security.kubernetes.io/enforce=restricted
kubectl patch deployment api -n payments --patch-file /dev/stdin <<'EOF'
spec:
  template:
    spec:
      securityContext:
        runAsNonRoot: true
        runAsUser: 1000
        seccompProfile:
          type: RuntimeDefault
      containers:
        - name: busybox
          securityContext:
            allowPrivilegeEscalation: false
            capabilities:
              drop: [ALL]
EOF
kubectl rollout status deployment/api -n payments --timeout=120s
