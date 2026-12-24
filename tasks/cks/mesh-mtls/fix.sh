#!/bin/bash
set -euo pipefail
kubectl label namespace bank istio-injection=enabled
kubectl rollout restart deployment -n bank
kubectl rollout status deployment/web -n bank --timeout=180s
kubectl rollout status deployment/ledger -n bank --timeout=180s
kubectl apply -f - <<'EOF'
apiVersion: security.istio.io/v1
kind: PeerAuthentication
metadata:
  name: default
  namespace: bank
spec:
  mtls:
    mode: STRICT
EOF
for _ in $(seq 30); do
  if [ "$(kubectl get pods -n bank --no-headers | wc -l)" = 2 ] &&
    ! kubectl exec -n outside deploy/client -- wget -qO- -T 3 ledger.bank > /dev/null 2>&1; then exit 0; fi
  sleep 2
done
exit 1
