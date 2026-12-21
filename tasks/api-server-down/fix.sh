#!/bin/bash
set -euo pipefail
cd /etc/kubernetes/manifests
api=$(sed 's#:2389#:2379#' kube-apiserver.yaml)
scheduler=$(sed 's#/etc/kubernetes/scheduler.yaml#/etc/kubernetes/scheduler.conf#' kube-scheduler.yaml)
echo "$api" > kube-apiserver.yaml
echo "$scheduler" > kube-scheduler.yaml
