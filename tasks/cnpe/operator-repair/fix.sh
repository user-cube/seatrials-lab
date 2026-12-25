#!/bin/bash
set -euo pipefail
kubectl set env deployment/website-operator -n operators WATCH_NAMESPACE=shop
kubectl rollout status deployment/website-operator -n operators --timeout=120s
kubectl patch rolebinding website-operator -n shop --type json -p '[{"op":"replace","path":"/subjects/0/namespace","value":"operators"}]'
kubectl patch role website-operator -n shop --type json -p '[{"op":"replace","path":"/rules/2/verbs","value":["get","list","watch","create","patch","delete"]}]'
kubectl wait website/home website/blog -n shop --for=jsonpath='{.status.phase}'=Running --timeout=120s
kubectl wait website/old-sale -n shop --for=delete --timeout=60s
kubectl rollout status deployment/home -n shop --timeout=120s
kubectl rollout status deployment/blog -n shop --timeout=120s
