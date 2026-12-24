# Write only the failed requests to the logs

Every request in the mesh goes through a proxy, Envoy, which can write a line about it. So you get the same log for all the applications, also for those that write none.

Run every command on `lab-cp`.

## 1. See how it is now

```bash
kubectl get pods -n shop
kubectl logs -n shop deploy/api --all-containers --tail=5
```

There is no line about a request.

## 2. Turn on the log

```bash
kubectl apply -f - <<'EOF'
apiVersion: telemetry.istio.io/v1
kind: Telemetry
metadata:
  name: errors
  namespace: shop
spec:
  accessLogging:
    - providers:
        - name: envoy
      filter:
        expression: response.code >= 500
EOF
```

- `envoy` is a provider that Istio always has. It writes to the log of the container `istio-proxy`
- `filter` chooses the requests. The expression is in CEL, the same language of the ValidatingAdmissionPolicies
- Without a `selector`, it is for all the Pods of the namespace

## 3. Read the log

```bash
sleep 20
kubectl logs -n shop deploy/api -c istio-proxy --tail=5
```

Each line has the method and the path, the code, the time in milliseconds and the addresses. All of them have the same path, with the code `500`. Write it:

```bash
kubectl logs -n shop deploy/api -c istio-proxy --tail=100 | grep -oE '"GET /v1/[a-z]+ HTTP/1.1" 500' | head -1 | cut -d' ' -f2 | sudo tee /opt/path.txt
```

## Good to know

- After the code, there are the flags of Envoy, which say why a request failed. `-` means that the answer came from the application. `UH` means no healthy Pods, `UF` a failed connection, and `UO` too many requests.
- The proxies of both sides write a line. If only the one of the client has it, the request did not arrive.
- `meshConfig.accessLogFile: /dev/stdout` turns on the log for the whole mesh, without a filter.
- For traffic that is not HTTP, or outside a mesh, `hubble observe` of Cilium shows the packets, with `--verdict DROPPED` for the refused ones.

## Read more

- [Istio: Envoy Access Logs](https://istio.io/latest/docs/tasks/observability/logs/access-log/)
- [Istio: Configure access logs with Telemetry API](https://istio.io/latest/docs/tasks/observability/logs/telemetry-api/)
- [Cilium: Hubble](https://docs.cilium.io/en/stable/observability/hubble/)
