#!/bin/bash
set -euo pipefail
kubectl apply -f - <<'EOF'
apiVersion: k8s.cni.cncf.io/v1
kind: NetworkAttachmentDefinition
metadata:
  name: storage
  namespace: media
spec:
  config: |
    {
      "cniVersion": "0.3.1",
      "name": "storage",
      "type": "bridge",
      "bridge": "br-storage",
      "ipam": {
        "type": "host-local",
        "subnet": "172.30.0.0/24",
        "rangeStart": "172.30.0.100",
        "rangeEnd": "172.30.0.150"
      }
    }
EOF
kubectl patch deployment player -n media -p '{"spec": {"template": {"metadata": {"annotations": {"k8s.v1.cni.cncf.io/networks": "storage@storage0"}}}}}'
kubectl rollout status deployment/player -n media --timeout=120s
