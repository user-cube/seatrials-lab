#!/bin/bash
# Two teams in the same cluster, and the monitoring of the platform.
set -euo pipefail
for ns in blue green monitoring; do
  kubectl create namespace $ns
  kubectl create deployment web -n $ns --image=nginx:alpine
  kubectl expose deployment web -n $ns --port=80
done
kubectl create priorityclass important --value=1000 --description='For the applications that the customers use'
for ns in blue green monitoring; do kubectl rollout status deployment/web -n $ns --timeout=180s; done
