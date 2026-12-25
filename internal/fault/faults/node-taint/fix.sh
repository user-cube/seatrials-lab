#!/bin/bash
set -euo pipefail
for node in $(kubectl get nodes -o name); do kubectl taint nodes "${node#node/}" maintenance- > /dev/null 2>&1 || true; done
