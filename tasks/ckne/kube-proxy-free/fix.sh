#!/bin/bash
set -euo pipefail
cilium upgrade --version 1.20.6 --reuse-values \
  --set kubeProxyReplacement=true \
  --set k8sServiceHost=10.110.0.11 \
  --set k8sServicePort=6443
kubectl rollout status daemonset/cilium -n kube-system --timeout=180s
kubectl delete daemonset,configmap kube-proxy -n kube-system
kubectl wait pod -n kube-system -l k8s-app=kube-proxy --for=delete --timeout=60s
