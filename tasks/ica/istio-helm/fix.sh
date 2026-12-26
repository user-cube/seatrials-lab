#!/bin/bash
set -euo pipefail
helm repo add istio https://blob.istio.io/istio-release/charts
helm repo update
helm install istio-base istio/base -n istio-system --create-namespace --version 1.31.6 --set defaultRevision=default
helm install istiod istio/istiod -n istio-system --version 1.31.6 -f /opt/istiod-values.yaml --wait
kubectl label namespace shop istio-injection=enabled
kubectl rollout restart deployment -n shop
for app in web api; do kubectl rollout status deployment/$app -n shop --timeout=180s; done
kubectl wait pod -n shop --for=delete -l '!security.istio.io/tlsMode' --timeout=90s
