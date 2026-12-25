#!/bin/bash
# Applications of two namespaces. Some of them, not always the same, have no owner.
set -euo pipefail
all=(shop/cart shop/catalog shop/search data/reports data/exports)
a=$((RANDOM % 5)); b=$(((a + 1 + RANDOM % 4) % 5))
kubectl create namespace shop
kubectl create namespace data
for i in 0 1 2 3 4; do
  name=${all[i]#*/}; ns=${all[i]%/*}
  kubectl create deployment $name -n $ns --image=nginx:alpine
  if [ $i != $a ] && [ $i != $b ]; then kubectl label deployment $name -n $ns owner=team-$ns; fi
done
for d in "${all[@]}"; do kubectl rollout status deployment/${d#*/} -n ${d%/*} --timeout=180s; done
for _ in $(seq 60); do kubectl get crd constrainttemplates.templates.gatekeeper.sh >/dev/null 2>&1 && break; sleep 2; done
