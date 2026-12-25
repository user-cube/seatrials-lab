#!/bin/bash
set -euo pipefail
kubectl apply -f - <<EOF
apiVersion: security.istio.io/v1
kind: RequestAuthentication
metadata:
  name: api
  namespace: shop
spec:
  selector:
    matchLabels:
      app: api
  jwtRules:
    - issuer: https://login.example.com
      jwks: '$(cat /opt/login/jwks.json)'
---
apiVersion: security.istio.io/v1
kind: AuthorizationPolicy
metadata:
  name: api
  namespace: shop
spec:
  selector:
    matchLabels:
      app: api
  action: ALLOW
  rules:
    - from:
        - source:
            requestPrincipals: ["https://login.example.com/*"]
      to:
        - operation:
            notPaths: [/admin, /admin/*]
    - from:
        - source:
            requestPrincipals: ["https://login.example.com/*"]
      to:
        - operation:
            paths: [/admin, /admin/*]
      when:
        - key: request.auth.claims[group]
          values: [admins]
EOF
sleep 5
