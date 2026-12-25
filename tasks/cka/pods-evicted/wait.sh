#!/bin/bash
# Waits until the node says that it has no memory, and the new Pods of the application find no place.
set -uo pipefail
for _ in $(seq 90); do
  node=$(kubectl get node lab-w1 -o jsonpath='{.status.conditions[?(@.type=="MemoryPressure")].status}')
  pending=$(kubectl get pods -n shop --field-selector=status.phase=Pending -o name | wc -l)
  if [ "$node" = True ] && [ "$pending" = 2 ]; then exit 0; fi
  sleep 2
done
echo "lab-w1 still runs its Pods" >&2
exit 1
