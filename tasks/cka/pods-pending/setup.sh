#!/bin/bash
# An application that reserves most of the worker and uses almost nothing, and one that no longer fits.
set -euo pipefail
kubectl create namespace shop
kubectl create namespace batch
deploy() { # namespace, name, CPU
  kubectl create deployment "$2" -n "$1" --image=nginx:alpine --replicas=2 --dry-run=client -o yaml |
    kubectl set resources --local -f - --requests="cpu=$3,memory=32Mi" -o yaml | kubectl apply -f -
}
# What is free on the worker, in thousandths of a CPU.
cpu() { if [[ $1 == *m ]]; then echo "${1%m}"; else echo $(($1 * 1000)); fi; }
total=$(cpu "$(kubectl get node lab-w1 -o jsonpath='{.status.allocatable.cpu}')")
used=0
for c in $(kubectl get pods -A --field-selector=spec.nodeName=lab-w1 -o jsonpath='{.items[*].spec.containers[*].resources.requests.cpu}'); do used=$((used + $(cpu "$c"))); done
deploy batch report "$(((total - used - 100) / 2))m"
kubectl rollout status deployment/report -n batch --timeout=180s
deploy shop checkout 300m
sleep 5
[ "$(kubectl get pods -n shop --field-selector=status.phase=Pending -o name | wc -l)" = 2 ]
