#!/bin/bash
set -euo pipefail
edit /etc/kubernetes/manifests/kube-controller-manager.yaml 's/--controllers=[^ ]*$/&,-replicaset-controller/'
for _ in $(seq 90); do
  pod=$(kubectl get pod "kube-controller-manager-$NODE" -n kube-system -o jsonpath='{.spec.containers[0].command} {.status.containerStatuses[0].ready}' 2> /dev/null || true)
  if [[ $pod == *-replicaset-controller*true ]]; then break; fi
  sleep 1
done
app
