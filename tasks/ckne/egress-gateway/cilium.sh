#!/bin/bash
# Cilium with the egress gateway on, and two applications with a Pod on each node.
set -euo pipefail
kubectl delete pod -n kube-system -l k8s-app=kube-dns --force --grace-period=0
# With the address of the API server, Cilium does not wait for kube-proxy when the nodes start again.
cilium install --version 1.20.6 \
  --set k8sServiceHost=10.110.0.11 --set k8sServicePort=6443 --set operator.replicas=1 --set ipam.mode=kubernetes \
  --set kubeProxyReplacement=true --set bpf.masquerade=true --set egressGateway.enabled=true \
  --set 'devices={eth+,partner+}'
cilium status --wait --wait-duration 4m > /dev/null
kubectl create namespace bank
for app in billing web; do
  kubectl create deployment $app -n bank --image=nginx:alpine --dry-run=client -o json |
    jq '.kind = "DaemonSet" | del(.spec.replicas, .spec.strategy, .status) | .spec.template.spec.tolerations = [{operator: "Exists"}]' | kubectl apply -f -
done
for app in billing web; do kubectl rollout status daemonset/$app -n bank --timeout=120s; done
