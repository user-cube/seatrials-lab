#!/bin/bash
set -euo pipefail
until name=$(curl -s 'http://lab-cp:30093/allocation?window=1h&aggregate=controller' | jq -er '[.data[0] // {} | to_entries[] | select(.value.properties.namespace == "shop" and .value.ramByteUsageAverage > 0)] | select(length == 3) | max_by(.value.ramByteRequestAverage - .value.ramByteUsageAverage).value.properties.controller'); do sleep 10; done
echo "$name" > /opt/most-idle.txt
kubectl set resources deployment "$name" -n shop --requests=memory=64Mi
kubectl rollout status deployment "$name" -n shop --timeout=120s
