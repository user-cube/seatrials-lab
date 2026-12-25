# Send the traces to Jaeger without private data

A collector has receivers, processors and exporters. Nothing runs until a pipeline uses it.

Run every command on `lab-cp`.

## 1. Get the configuration

```bash
kubectl get configmap collector -n tracing -o jsonpath='{.data.config\.yaml}'
```

## 2. Write the new one

```bash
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
```

- `filter` drops a span when a condition is true
- `resource` changes what is said about the application, and `attributes` what is said about each span
- The processors run in the order of the pipeline. The filter is first, so there is less work for the others, and `batch` is last

## 3. Use it

```bash
kubectl create configmap collector -n tracing --from-file=config.yaml --dry-run=client -o yaml | kubectl apply -f -
kubectl rollout restart deployment/collector -n tracing
kubectl rollout status deployment/collector -n tracing --timeout=120s
```

The collector reads its file only when it starts. That is why it needs the restart.

## 4. Confirm

```bash
sleep 45
curl -s http://localhost:30686/api/v3/services | jq -c .services
curl -s -G http://localhost:30686/api/v3/traces -d query.service_name=checkout -d query.num_traces=1 \
  -d query.start_time_min=$(date -u -d '-1 min' +%FT%TZ) -d query.start_time_max=$(date -u +%FT%TZ) |
  jq -c '.result.resourceSpans[0] | .resource.attributes, .scopeSpans[0].spans[0].attributes'
```

`checkout` and `payments` are there, and `health` is not. The spans have `order.size`, and not `customer.email`.

## Good to know

- When the collector does not start, read `kubectl logs -n tracing deploy/collector`. It says the line that is wrong.
- The exporter `debug` with `verbosity: detailed` writes each span in the log. It is good to see the names of the attributes.
- One place that removes private data is safer than a rule in each application.
- To keep only a part of the traces, use `probabilistic_sampler`, or `tail_sampling` to keep all the ones with errors.

## Read more

- [OpenTelemetry: Collector configuration](https://opentelemetry.io/docs/collector/configuration/)
- [OpenTelemetry: Handling sensitive data](https://opentelemetry.io/docs/security/handling-sensitive-data/)
