#!/bin/bash
set -euo pipefail
kubectl patch deployment worker -n batch -p '{"spec": {"template": {"spec": {"securityContext": {"seccompProfile": {"type": "Localhost", "localhostProfile": "profiles/no-chmod.json"}}}}}}'
kubectl rollout status deployment/worker -n batch --timeout=120s
