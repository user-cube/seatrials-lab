#!/bin/bash
# Cilium with Hubble, and no metrics of Hubble.
set -euo pipefail
kubectl delete pod -n kube-system -l k8s-app=kube-dns --force --grace-period=0
# With the address of the API server, Cilium does not wait for kube-proxy when the nodes start again.
cilium install --version 1.20.6 \
  --set k8sServiceHost=10.110.0.11 --set k8sServicePort=6443 --set operator.replicas=1 --set ipam.mode=kubernetes
cilium status --wait --wait-duration 4m > /dev/null
