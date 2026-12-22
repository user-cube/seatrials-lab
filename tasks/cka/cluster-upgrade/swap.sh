#!/bin/bash
# The control plane is ready again, so the worker is next.
set -euo pipefail
version=$(kubelet --version | cut -d' ' -f2)
kubectl wait --for=jsonpath='{.status.nodeInfo.kubeletVersion}'="$version" node/cka-cp --timeout=90s
kubectl wait --for=condition=Ready node/cka-cp --timeout=90s

# The new kubelet restarts the static Pods, so the API server goes away for a
# moment. Wait until it answers for 15 seconds without a break.
ready=0
for _ in $(seq 120); do
  if kubectl get --raw /readyz > /dev/null 2>&1; then ready=$((ready + 1)); else ready=0; fi
  if [ $ready = 15 ]; then break; fi
  sleep 1
done
kubectl uncordon cka-cp
kubectl drain cka-w1 --ignore-daemonsets --delete-emptydir-data --timeout=120s
