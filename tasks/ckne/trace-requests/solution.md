# Find a slow service with traces

A trace follows one request through all the services. In a mesh, the proxy of each Pod writes a span, with the time that its service took, and sends it to a place such as Jaeger.

Run every command on `lab-cp`.

## 1. See what is there

```bash
kubectl get pods -n shop
kubectl get configmap istio -n istio-system -o yaml
traces
```

The configuration has `jaeger` in `extensionProviders`, but nothing uses it, so there are no traces.

## 2. Turn on the traces

```bash
kubectl apply -f - <<'EOF'
apiVersion: telemetry.istio.io/v1
kind: Telemetry
metadata:
  name: tracing
  namespace: shop
spec:
  tracing:
    - providers:
        - name: jaeger
      randomSamplingPercentage: 100
EOF
```

- `providers` has the name from the configuration of Istio
- `randomSamplingPercentage` is how many requests make a trace. Without it, only 1 in 100 does
- In the namespace `istio-system`, the same object is for the whole mesh

## 3. Make some requests

```bash
sleep 5
ip=$(kubectl get service web -n shop -o jsonpath='{.spec.clusterIP}')
for i in 1 2 3; do curl -s http://$ip:8080; done
sleep 8
traces
```

Each trace starts with `web`, which takes about 650 ms. Look at the lines with `answers`: two of the other services take some milliseconds, and one takes about 600 ms.

## 4. Write the name

Write the name of that service. This finds it alone:

```bash
traces | awk '$4 == "answers" && $3 != "web.shop" && $1 > 300 {print $3; exit}' | cut -d. -f1 | sudo tee /opt/slow.txt
```

## Good to know

- The proxies do not know which request came from which. The application must copy the headers `traceparent` and `tracestate` to its own requests. Without that, each service has a separate trace.
- In production, 100% is a lot of data. Teams often use 1%, or keep only the slow requests and the errors with the OpenTelemetry Collector.
- `traces` is a small program of this lab. In a real cluster, open the page of Jaeger with `kubectl port-forward -n tracing service/jaeger 16686`.

## Read more

- [Istio: Distributed Tracing](https://istio.io/latest/docs/tasks/observability/distributed-tracing/)
- [Istio: Telemetry](https://istio.io/latest/docs/reference/config/telemetry/)
- [Jaeger](https://www.jaegertracing.io/docs/latest/)
