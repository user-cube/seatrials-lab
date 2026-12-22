#!/bin/bash
set -euo pipefail
kubectl apply -f - <<'EOF'
apiVersion: networking.k8s.io/v1
kind: Ingress
metadata:
  name: shop
  namespace: shop
spec:
  ingressClassName: traefik
  tls:
    - hosts:
        - shop.example.com
      secretName: shop-tls
  rules:
    - host: shop.example.com
      http:
        paths:
          - path: /admin
            pathType: Prefix
            backend:
              service:
                name: admin
                port:
                  number: 8080
          - path: /
            pathType: Prefix
            backend:
              service:
                name: store
                port:
                  number: 80
EOF
# The controller needs a moment to read it.
for _ in $(seq 20); do
  if curl -s --max-time 3 -H 'Host: shop.example.com' http://10.110.0.11:30080/ | grep -x store > /dev/null; then exit 0; fi
  sleep 1
done
echo "the Ingress does not answer" >&2
exit 1
