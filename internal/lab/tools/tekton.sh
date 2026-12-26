#!/bin/bash
# Tekton Pipelines.
set -euo pipefail
file=$(mktemp)
curl -fsSL -o "$file" https://github.com/tektoncd/pipeline/releases/download/v1.20.0/release.yaml
echo "3874744ba621599aecd6680006cd1bd3aaf7a761db8f6e37d62c8ae41deee958  $file" | sha256sum -c -
kubectl apply --server-side -f "$file" > /dev/null
rm "$file"
