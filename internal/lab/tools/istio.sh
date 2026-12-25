#!/bin/bash
# Istio with less memory than usual, so that it fits in the nodes.
set -euo pipefail
istioctl install -y --set profile=minimal \
  --set values.pilot.resources.requests.cpu=50m --set values.pilot.resources.requests.memory=128Mi \
  --set values.global.proxy.resources.requests.cpu=10m --set values.global.proxy.resources.requests.memory=40Mi < /dev/null
