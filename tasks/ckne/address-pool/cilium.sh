#!/bin/bash
# Cilium with pools of addresses, and two applications.
set -euo pipefail
kubectl delete pod -n kube-system -l k8s-app=kube-dns --force --grace-period=0
# With the address of the API server, Cilium does not wait for kube-proxy when the nodes start again.
cilium install --version 1.20.6 \
  --set k8sServiceHost=10.110.0.11 --set k8sServicePort=6443 --set operator.replicas=1 --set ipam.mode=multi-pool \
  --set kubeProxyReplacement=true --set bpf.masquerade=true \
  --set 'ipam.operator.autoCreateCiliumPodIPPools.default.ipv4.cidrs={10.244.0.0/16}' \
  --set ipam.operator.autoCreateCiliumPodIPPools.default.ipv4.maskSize=24
cilium status --wait --wait-duration 4m > /dev/null
for app in billing/ledger shop/web; do
  kubectl create namespace "${app%/*}"
  kubectl create deployment "${app#*/}" -n "${app%/*}" --image=nginx:alpine --replicas=2
  kubectl expose deployment "${app#*/}" -n "${app%/*}" --port=80
done
kubectl rollout status deployment/ledger -n billing --timeout=120s
kubectl rollout status deployment/web -n shop --timeout=120s
kubectl rollout status deployment/coredns -n kube-system --timeout=120s
