#!/bin/bash
# The Gateway API with Istio, two servers that behave like a language model, and an endpoint picker.
set -euo pipefail
version=1.32.2
arch=$(dpkg --print-architecture)
case $arch in
  amd64) sum=c227513cc33f90c84c303d50642eee987c3a9081a1a07ed8a989625503abc9e1 ;;
  arm64) sum=6c264cd9f87c89d41caedaa42b36159ceebe7d41d8110ff140779311042258db ;;
esac
tmp=$(mktemp -d)
curl -fsSL -o "$tmp/istioctl.tgz" "https://github.com/istio/istio/releases/download/$version/istioctl-$version-linux-$arch.tar.gz"
echo "$sum  $tmp/istioctl.tgz" | sha256sum -c -
tar xzf "$tmp/istioctl.tgz" -C /usr/local/bin istioctl
rm -r "$tmp"
kubectl apply --server-side -f https://github.com/kubernetes-sigs/gateway-api/releases/download/v1.7.0/standard-install.yaml > /dev/null
kubectl apply --server-side -f https://github.com/kubernetes-sigs/gateway-api-inference-extension/releases/download/v1.6.2/v1-manifests.yaml
kubectl wait --for=condition=Established --timeout=60s crd/gateways.gateway.networking.k8s.io \
  crd/httproutes.gateway.networking.k8s.io crd/inferencepools.inference.networking.k8s.io
istioctl install -y --set profile=minimal \
  --set values.pilot.env.SUPPORT_GATEWAY_API_INFERENCE_EXTENSION=true --set values.pilot.env.ENABLE_GATEWAY_API_INFERENCE_EXTENSION=true \
  --set values.pilot.resources.requests.cpu=50m --set values.pilot.resources.requests.memory=128Mi \
  --set values.global.proxy.resources.requests.cpu=10m --set values.global.proxy.resources.requests.memory=40Mi < /dev/null
kubectl create namespace ai
kubectl apply -f - <<'EOF'
apiVersion: rbac.authorization.k8s.io/v1
kind: Role
metadata:
  name: picker
  namespace: ai
rules:
  - apiGroups: [inference.networking.k8s.io]
    resources: [inferencepools]
    verbs: [get, list, watch]
  - apiGroups: [""]
    resources: [pods]
    verbs: [get, list, watch]
---
apiVersion: v1
kind: ServiceAccount
metadata:
  name: picker
  namespace: ai
---
apiVersion: rbac.authorization.k8s.io/v1
kind: RoleBinding
metadata:
  name: picker
  namespace: ai
roleRef:
  apiGroup: rbac.authorization.k8s.io
  kind: Role
  name: picker
subjects:
  - kind: ServiceAccount
    name: picker
---
apiVersion: apps/v1
kind: Deployment
metadata:
  name: picker
  namespace: ai
spec:
  selector:
    matchLabels:
      app: picker
  template:
    metadata:
      labels:
        app: picker
    spec:
      serviceAccountName: picker
      containers:
        - name: picker
          image: ghcr.io/llm-d/llm-d-router-endpoint-picker:v1.1.0
          args: [--pool-name, llama, --pool-namespace, ai, --grpc-port, "9002", --grpc-health-port, "9003"]
---
apiVersion: v1
kind: Service
metadata:
  name: picker
  namespace: ai
spec:
  selector:
    app: picker
  ports:
    - port: 9002
      appProtocol: http2
---
apiVersion: networking.istio.io/v1
kind: DestinationRule
metadata:
  name: picker
  namespace: ai
spec:
  host: picker
  trafficPolicy:
    tls:
      mode: SIMPLE
      insecureSkipVerify: true
---
apiVersion: apps/v1
kind: Deployment
metadata:
  name: llama
  namespace: ai
spec:
  replicas: 2
  selector:
    matchLabels:
      app: llama
  template:
    metadata:
      labels:
        app: llama
    spec:
      containers:
        - name: server
          image: ghcr.io/llm-d/llm-d-inference-sim:v0.7.1
          args: [--model, llama, --port, "8000"]
          env:
            - name: POD_NAME
              valueFrom: {fieldRef: {fieldPath: metadata.name}}
            - name: POD_IP
              valueFrom: {fieldRef: {fieldPath: status.podIP}}
            - name: NAMESPACE
              valueFrom: {fieldRef: {fieldPath: metadata.namespace}}
          ports:
            - containerPort: 8000
          readinessProbe:
            httpGet:
              path: /health
              port: 8000
---
apiVersion: gateway.networking.k8s.io/v1
kind: Gateway
metadata:
  name: models
  namespace: ai
  annotations:
    networking.istio.io/service-type: ClusterIP
spec:
  gatewayClassName: istio
  listeners:
    - name: http
      protocol: HTTP
      port: 80
EOF
kubectl rollout status deployment/llama -n ai --timeout=180s
kubectl wait gateway/models -n ai --for=condition=Programmed --timeout=120s
