#!/bin/bash
set -euo pipefail
kubectl get configmap kube-proxy -n kube-system -o yaml | sed -E 's/^( +mode:) iptable$/\1 iptables/' | kubectl replace -f -
kubectl rollout restart daemonset/kube-proxy -n kube-system
kubectl rollout status daemonset/kube-proxy -n kube-system --timeout=180s
