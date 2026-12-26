#!/bin/bash
set -euo pipefail
kubectl patch deployment web -n shop --type=merge -p '{"spec":{"template":{"metadata":{"labels":{"sidecar.istio.io/inject":null}}}}}'
kubectl patch sidecar cart -n shop --type=merge -p '{"spec":{"egress":[{"hosts":["./*","istio-system/*","bank/*"]}]}}'
kubectl patch deployment jobs -n shop --type=merge -p '{"spec":{"template":{"metadata":{"annotations":{"traffic.sidecar.istio.io/excludeOutboundPorts":null}}}}}'
for app in web jobs; do kubectl rollout status deployment/$app -n shop --timeout=180s; done
sleep 5
