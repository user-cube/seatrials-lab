#!/bin/bash
# Waits until the cluster notices that the node is gone.
set -uo pipefail
for _ in $(seq 60); do
  node=$(kubectl get node lab-w1 -o jsonpath='{.status.conditions[?(@.type=="Ready")].status}')
  web=$(kubectl get deployment web -n shop -o jsonpath='{.status.readyReplicas}')
  if [ "$node" = Unknown ] && [ -z "$web" ]; then exit 0; fi
  sleep 2
done
echo "lab-w1 is still Ready" >&2
exit 1
