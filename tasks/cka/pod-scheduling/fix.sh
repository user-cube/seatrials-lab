#!/bin/bash
set -euo pipefail
kubectl patch deployment report -n batch --type=strategic -p '{
  "spec":{"template":{"spec":{
    "tolerations":[{"key":"dedicated","operator":"Equal","value":"reports","effect":"NoSchedule"}],
    "containers":[{"name":"report","resources":{"requests":{"cpu":"250m","memory":"256Mi"},"limits":{"memory":"256Mi"}}}]
  }}}}'
kubectl rollout status deployment/report -n batch --timeout=180s
