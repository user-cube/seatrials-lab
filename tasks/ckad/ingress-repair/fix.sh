#!/bin/bash
set -euo pipefail
kubectl apply -f - <<'EOF'
apiVersion: networking.k8s.io/v1
kind: Ingress
metadata:
  name: wiki
  namespace: docs
spec:
  ingressClassName: traefik
  rules:
    - host: wiki.example.com
      http:
        paths:
          - path: /files
            pathType: Prefix
            backend:
              service:
                name: files
                port:
                  number: 80
          - path: /
            pathType: Prefix
            backend:
              service:
                name: wiki
                port:
                  number: 8080
EOF
# The controller needs a moment to read it.
for _ in $(seq 20); do
  if curl -s --max-time 3 -H 'Host: wiki.example.com' http://10.110.0.11:30080/ | grep -x wiki > /dev/null; then exit 0; fi
  sleep 1
done
echo "the Ingress does not answer" >&2
exit 1
