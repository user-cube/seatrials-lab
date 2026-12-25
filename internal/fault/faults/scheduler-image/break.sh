#!/bin/bash
set -euo pipefail
edit /etc/kubernetes/manifests/kube-scheduler.yaml 's#\(image: .*/kube-scheduler:v[0-9.]*\)$#\1-1#'
down kube-scheduler
sleep 3
app
