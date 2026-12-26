#!/bin/bash
set -euo pipefail
istioctl install -y --set profile=minimal --revision=1-31-6 -f /opt/small.yaml < /dev/null
kubectl label namespace shop istio.io/rev=1-31-6 --overwrite
old=$(kubectl get pods -n shop -o name)
kubectl rollout restart deployment -n shop
for app in web api; do kubectl rollout status deployment/$app -n shop --timeout=180s; done
kubectl wait -n shop --for=delete $old --timeout=90s
