#!/bin/bash
# First fault: the scheduler has a wrong path for its kubeconfig. The new
# Deployment gets no node, so its Pods stay Pending.
set -euo pipefail
file=/etc/kubernetes/manifests/kube-scheduler.yaml
new=$(sed 's#--kubeconfig=/etc/kubernetes/scheduler.conf#--kubeconfig=/etc/kubernetes/scheduler.yaml#' $file)
grep -q -- '--kubeconfig=/etc/kubernetes/scheduler.yaml' <<< "$new"
echo "$new" > $file
broken() {
  s=$(kubectl get pod kube-scheduler-cka-cp -n kube-system -o jsonpath='{.spec.containers[0].command} {.status.containerStatuses[0].ready}')
  [[ $s == *scheduler.yaml*false ]]
}
for _ in $(seq 60); do
  if broken; then break; fi
  sleep 1
done
broken
kubectl create namespace shop
kubectl create deployment web -n shop --image=nginx:alpine --replicas=2
sleep 5
[ "$(kubectl get pods -n shop --field-selector=status.phase=Pending -o name | wc -l)" = 2 ]
