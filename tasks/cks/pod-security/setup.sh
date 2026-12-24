#!/bin/bash
set -euo pipefail
kubectl create namespace payments
kubectl create deployment api -n payments --image=busybox:1.37 --port=8080 -- \
  sh -c 'mkdir -p /tmp/www && echo ok > /tmp/www/index.html && exec httpd -f -p 8080 -h /tmp/www'
kubectl rollout status deployment/api -n payments --timeout=120s
