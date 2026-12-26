#!/bin/bash
# Jaeger, a collector that only writes to its log, and three applications that send traces to it.
set -euo pipefail
kubectl create namespace tracing
kubectl create namespace shop
kubectl create configmap collector -n tracing --from-file=config.yaml=/dev/stdin <<'EOF'
receivers:
  otlp:
    protocols:
      grpc:
        endpoint: 0.0.0.0:4317
processors:
  batch: {}
exporters:
  debug: {}
extensions:
  health_check:
    endpoint: 0.0.0.0:13133
service:
  extensions: [health_check]
  pipelines:
    traces:
      receivers: [otlp]
      processors: [batch]
      exporters: [debug]
EOF
kubectl apply -f - <<'EOF'
apiVersion: apps/v1
kind: Deployment
metadata:
  name: jaeger
  namespace: tracing
spec:
  selector:
    matchLabels: {app: jaeger}
  template:
    metadata:
      labels: {app: jaeger}
    spec:
      containers:
        - name: jaeger
          image: jaegertracing/jaeger:2.23.0
          resources: {limits: {memory: 300Mi}}
          readinessProbe: {httpGet: {path: /, port: 16686}}
---
apiVersion: v1
kind: Service
metadata:
  name: jaeger
  namespace: tracing
spec:
  type: NodePort
  selector: {app: jaeger}
  ports:
    - {name: ui, port: 16686, nodePort: 30686}
    - {name: otlp, port: 4317}
---
apiVersion: apps/v1
kind: Deployment
metadata:
  name: collector
  namespace: tracing
spec:
  selector:
    matchLabels: {app: collector}
  template:
    metadata:
      labels: {app: collector}
    spec:
      containers:
        - name: collector
          image: ghcr.io/open-telemetry/opentelemetry-collector-releases/opentelemetry-collector-contrib:0.167.0
          args: [--config=/etc/otelcol/config.yaml]
          resources: {limits: {memory: 200Mi}}
          readinessProbe: {httpGet: {path: /, port: 13133}}
          volumeMounts: [{name: config, mountPath: /etc/otelcol}]
      volumes: [{name: config, configMap: {name: collector}}]
---
apiVersion: v1
kind: Service
metadata:
  name: collector
  namespace: tracing
spec:
  selector: {app: collector}
  ports: [{name: otlp, port: 4317}]
EOF
for name in checkout payments health; do
  kubectl apply -f - <<EOF
apiVersion: apps/v1
kind: Deployment
metadata:
  name: $name
  namespace: shop
spec:
  selector:
    matchLabels: {app: $name}
  template:
    metadata:
      labels: {app: $name}
    spec:
      terminationGracePeriodSeconds: 1
      containers:
        - name: app
          image: ghcr.io/open-telemetry/opentelemetry-collector-contrib/telemetrygen:v0.167.0
          args: [traces, --otlp-insecure, --otlp-endpoint=collector.tracing:4317, --service=$name, --rate=1, --duration=inf, '--telemetry-attributes=customer.email="ana@example.com"', '--telemetry-attributes=order.size="3"']
EOF
done
for d in tracing/jaeger tracing/collector shop/checkout shop/payments shop/health; do kubectl rollout status deployment/${d#*/} -n ${d%/*} --timeout=300s; done
