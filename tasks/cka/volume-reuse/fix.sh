#!/bin/bash
set -euo pipefail
kubectl patch pv ledger-pv --type=json -p='[{"op":"remove","path":"/spec/claimRef"}]'
kubectl apply -f - <<'EOF'
apiVersion: v1
kind: PersistentVolumeClaim
metadata:
  name: ledger
  namespace: shop
spec:
  accessModes: [ReadWriteOnce]
  storageClassName: manual
  volumeName: ledger-pv
  resources:
    requests:
      storage: 2Gi
EOF
kubectl rollout status deployment/ledger -n shop --timeout=180s
