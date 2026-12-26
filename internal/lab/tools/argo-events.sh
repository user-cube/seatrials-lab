#!/bin/bash
# The controller of Argo Events. The event bus, the sources and the sensors are yours to create.
set -euo pipefail
file=$(mktemp)
curl -fsSL -o "$file" https://raw.githubusercontent.com/argoproj/argo-events/v1.9.14/manifests/install.yaml
echo "22f72e01983dcc7291fe45447c948d4837f15df67c1ef2f1bbc8d4deda5d7e06  $file" | sha256sum -c -
kubectl create namespace argo-events
kubectl apply --server-side -n argo-events -f "$file" > /dev/null
rm "$file"
