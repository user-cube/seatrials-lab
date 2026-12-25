#!/bin/bash
set -euo pipefail
nodes=$(kubectl get nodes -l '!node-role.kubernetes.io/control-plane' -o name)
if [ -z "$nodes" ]; then nodes=$(kubectl get nodes -o name); fi
for node in $nodes; do kubectl taint nodes "${node#node/}" maintenance=true:NoSchedule --overwrite; done
app
