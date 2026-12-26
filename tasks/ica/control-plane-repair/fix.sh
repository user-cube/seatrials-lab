#!/bin/bash
set -euo pipefail
kubectl patch deployment istiod -n istio-system --type=merge -p '{"spec":{"template":{"spec":{"nodeSelector":null}}}}'
kubectl rollout status deployment/istiod -n istio-system --timeout=180s
kubectl patch service istiod -n istio-system -p '{"spec":{"ports":[{"port":443,"targetPort":15017}]}}'
sleep 5
kubectl rollout restart deployment orders -n shop
kubectl rollout status deployment/orders -n shop --timeout=180s
