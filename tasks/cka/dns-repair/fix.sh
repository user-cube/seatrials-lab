#!/bin/bash
set -euo pipefail
kubectl get configmap coredns -n kube-system -o yaml | sed 's/kubernetes cluster.lan /kubernetes cluster.local /' | kubectl replace -f -
kubectl scale deployment coredns -n kube-system --replicas=2
kubectl rollout status deployment/coredns -n kube-system --timeout=180s
