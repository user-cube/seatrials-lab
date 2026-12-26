#!/bin/bash
set -euo pipefail
kubectl create secret tls shop -n istio-system --cert=/opt/tls/shop.crt --key=/opt/tls/shop.private
kubectl create secret tls partners -n istio-system --cert=/opt/tls/partners.crt --key=/opt/tls/partners.private
kubectl create secret generic partners-cacert -n istio-system --from-file=cacert=/opt/tls/clients-ca.crt
kubectl apply -f - <<'EOF'
apiVersion: networking.istio.io/v1
kind: Gateway
metadata:
  name: shop
  namespace: shop
spec:
  selector:
    istio: ingressgateway
  servers:
    - port:
        number: 80
        name: http
        protocol: HTTP
      hosts: [shop.example.com]
      tls:
        httpsRedirect: true
    - port:
        number: 443
        name: https-shop
        protocol: HTTPS
      hosts: [shop.example.com]
      tls:
        mode: SIMPLE
        credentialName: shop
    - port:
        number: 443
        name: https-partners
        protocol: HTTPS
      hosts: [partners.example.com]
      tls:
        mode: MUTUAL
        credentialName: partners
EOF
sleep 5
