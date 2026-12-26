#!/bin/bash
# Five applications. Two of them, not always the same, have no memory limit.
set -euo pipefail
all=(cart catalog payments reports search)
a=$((RANDOM % 5)); b=$(((a + 1 + RANDOM % 4) % 5))
kubectl create namespace shop
for i in 0 1 2 3 4; do
  kubectl create deployment ${all[i]} -n shop --image=nginx:alpine
  if [ $i != $a ] && [ $i != $b ]; then
    kubectl set resources deployment ${all[i]} -n shop --limits=memory=128Mi
  else
    echo ${all[i]} >> /var/lib/lab-no-limit
  fi
done
for d in "${all[@]}"; do kubectl rollout status deployment/$d -n shop --timeout=180s; done
