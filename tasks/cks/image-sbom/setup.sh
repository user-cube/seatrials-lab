#!/bin/bash
# The order of the containers changes each time.
set -euo pipefail
arch=$(dpkg --print-architecture)
case $arch in
  amd64) sum=cafd00b75a8df860fec54d19b9e24fb48556c0848d0abf9e40cd2eabb11a8710 ;;
  arm64) sum=921ad8ecd43b79b6f33122a6e85cb2a663e47b54007f08aceaf4e844a9c007cd ;;
esac
curl -fsSL -o /usr/local/bin/bom "https://github.com/kubernetes-sigs/bom/releases/download/v0.8.0/bom-$arch-linux"
echo "$sum  /usr/local/bin/bom" | sha256sum -c -
chmod 755 /usr/local/bin/bom
kubectl create namespace build
mapfile -t images < <(shuf -e 3.20.3 3.21.3 3.22.1)
kubectl apply -f - <<EOF
apiVersion: apps/v1
kind: Deployment
metadata:
  name: tools
  namespace: build
spec:
  selector:
    matchLabels:
      app: tools
  template:
    metadata:
      labels:
        app: tools
    spec:
      terminationGracePeriodSeconds: 1
      containers:
        - name: red
          image: alpine:${images[0]}
          command: [sleep, infinity]
        - name: green
          image: alpine:${images[1]}
          command: [sleep, infinity]
        - name: blue
          image: alpine:${images[2]}
          command: [sleep, infinity]
EOF
kubectl rollout status deployment/tools -n build --timeout=180s
