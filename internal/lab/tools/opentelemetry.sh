#!/bin/bash
# The OpenTelemetry Collector, which sends its traces to Jaeger, in the port 30686 of every node. The configuration of
# the Collector is in the ConfigMap collector.
set -euo pipefail
kubectl create namespace tracing
kubectl create configmap collector -n tracing --from-file=config.yaml=/dev/stdin <<'EOF'
receivers:
  otlp:
    protocols:
      grpc:
        endpoint: 0.0.0.0:4317
      http:
        endpoint: 0.0.0.0:4318
processors:
  batch: {}
exporters:
  debug: {}
  otlp_grpc/jaeger:
    endpoint: jaeger.tracing:4317
    tls:
      insecure: true
extensions:
  health_check:
    endpoint: 0.0.0.0:13133
service:
  extensions: [health_check]
  pipelines:
    traces:
      receivers: [otlp]
      processors: [batch]
      exporters: [otlp_grpc/jaeger]
    metrics:
      receivers: [otlp]
      processors: [batch]
      exporters: [debug]
    logs:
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
  ports:
    - {name: grpc, port: 4317}
    - {name: http, port: 4318}
EOF
