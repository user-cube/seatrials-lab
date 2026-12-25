#!/bin/bash
set -euo pipefail
kubectl patch daemonset kube-proxy -n kube-system --type=merge -p '{"spec":{"template":{"spec":{"nodeSelector":{"kubernetes.io/os":"linux-server"}}}}}'
kubectl wait pods -n kube-system -l k8s-app=kube-proxy --for=delete --timeout=120s
app
app_ready
