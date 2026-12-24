#!/bin/bash
set -euo pipefail
kubectl patch deployment viewer -n apps -p '{"spec": {"template": {"spec": {"securityContext": {"appArmorProfile": {"type": "Localhost", "localhostProfile": "container-read-only"}}}}}}'
kubectl rollout status deployment/viewer -n apps --timeout=120s
