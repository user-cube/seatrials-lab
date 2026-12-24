# Send requests to a language model with an InferencePool

A Service sends each request to the next Pod. That works when every request costs the same, but a prompt can take one second or one minute. An InferencePool has the Pods of a model, and asks an endpoint picker which one to use for each request.

Run every command on `lab-cp`.

## 1. See what is there

```bash
kubectl get pods,services,gateway -n ai --show-labels
kubectl explain inferencepool.spec
```

## 2. Create the pool and the route

```bash
kubectl apply -f - <<'EOF'
apiVersion: inference.networking.k8s.io/v1
kind: InferencePool
metadata:
  name: llama
  namespace: ai
spec:
  selector:
    matchLabels:
      app: llama
  targetPorts:
    - number: 8000
  endpointPickerRef:
    name: picker
    port:
      number: 9002
---
apiVersion: gateway.networking.k8s.io/v1
kind: HTTPRoute
metadata:
  name: llama
  namespace: ai
spec:
  parentRefs:
    - name: models
  rules:
    - matches:
        - path:
            type: PathPrefix
            value: /v1
      backendRefs:
        - group: inference.networking.k8s.io
          kind: InferencePool
          name: llama
EOF
```

- `selector` chooses the servers, and `targetPorts` is the port where they listen
- `endpointPickerRef` is the Service of the endpoint picker
- In the HTTPRoute, the pool is in the place of a Service. So `backendRefs` needs `group` and `kind`

## 3. Confirm

```bash
sleep 10
kubectl get inferencepool llama -n ai -o jsonpath='{.status.parents[*].conditions}' | jq
ip=$(kubectl get service models-istio -n ai -o jsonpath='{.spec.clusterIP}')
curl -i http://$ip/v1/completions -H 'Content-Type: application/json' -d '{"model": "llama", "prompt": "Hello"}'
```

The conditions `Accepted` and `ResolvedRefs` are `True`, and the answer is a `200` with a text. The header `x-inference-pod` has the name of the server.

## Good to know

- The endpoint picker reads the metrics of each server: how many requests wait, and how full its memory is. It can also prefer the server that already has the start of the prompt in its cache.
- The Gateway talks to the picker with `ext_proc` of Envoy, so the implementation of the Gateway must support it.
- `failureMode` in `endpointPickerRef` says what to do if the picker does not answer. `FailClose` refuses the request, and `FailOpen` uses any server.
- To move some requests to a new model, use two pools with `weight` in the same rule of the HTTPRoute.

## Read more

- [Gateway API Inference Extension](https://gateway-api-inference-extension.sigs.k8s.io/)
- [Istio: Gateway API Inference Extension](https://istio.io/latest/docs/tasks/traffic-management/ingress/gateway-api-inference-extension/)
