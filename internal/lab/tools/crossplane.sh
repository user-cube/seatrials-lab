#!/bin/bash
# Crossplane, without any provider.
set -euo pipefail
helm install crossplane crossplane --repo https://charts.crossplane.io/stable --version 2.5.0 -n crossplane-system --create-namespace \
  --set 'provider.defaultActivations=null' --set resourcesCrossplane.requests.memory=128Mi --set resourcesRBACManager.requests.memory=64Mi
