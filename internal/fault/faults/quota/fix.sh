#!/bin/bash
set -euo pipefail
kubectl delete quota team-limits -n tidepool --ignore-not-found
kubectl rollout restart deployment -n tidepool
