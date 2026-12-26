#!/bin/bash
set -euo pipefail
istioctl install -y --set profile=ambient -f /opt/small.yaml < /dev/null
kubectl label namespace bank istio.io/dataplane-mode=ambient
sleep 5
