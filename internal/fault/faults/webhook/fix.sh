#!/bin/bash
set -euo pipefail
kubectl delete validatingwebhookconfiguration tidepool-policy --ignore-not-found
kubectl rollout restart deployment -n tidepool
