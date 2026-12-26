#!/bin/bash
set -euo pipefail
cd "$(mktemp -d)"
cat > config.yaml <<'EOF'
receivers:
  otlp:
    protocols:
      grpc:
        endpoint: 0.0.0.0:4317
processors:
  filter:
    error_mode: ignore
    traces:
      span:
        - resource.attributes["service.name"] == "health"
  resource:
    attributes:
      - key: deployment.environment.name
        value: production
        action: upsert
  attributes:
    actions:
      - key: customer.email
        action: delete
  batch: {}
exporters:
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
      processors: [filter, resource, attributes, batch]
      exporters: [otlp_grpc/jaeger]
EOF
kubectl create configmap collector -n tracing --from-file=config.yaml --dry-run=client -o yaml | kubectl apply -f -
kubectl rollout restart deployment/collector -n tracing
kubectl rollout status deployment/collector -n tracing --timeout=120s
for _ in $(seq 40); do curl -s http://localhost:30686/api/v3/services | jq -e '.services | index("checkout") and index("payments")' >/dev/null && break; sleep 3; done
sleep 45
