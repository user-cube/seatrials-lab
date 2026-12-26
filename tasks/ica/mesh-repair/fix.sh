#!/bin/bash
set -euo pipefail
kubectl patch gateways.networking.istio.io shop -n shop --type=merge -p '{"spec":{"selector":{"istio":"ingressgateway"}}}'
kubectl patch destinationrule reviews -n shop --type=json -p '[{"op":"replace","path":"/spec/subsets/1/labels/version","value":"v2"}]'
kubectl patch service api -n shop --type=json -p '[{"op":"replace","path":"/spec/ports/0/name","value":"http"}]'
sleep 5
