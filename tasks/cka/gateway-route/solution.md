# Route traffic with the Gateway API

A Gateway is the entry point: a port and a protocol, and the class that says which controller runs it. An HTTPRoute attaches to the Gateway, and sends hosts and paths to Services.

Run every command on `lab-cp`.

## 1. Look at what exists

```bash
kubectl get gatewayclass
kubectl get service -n shop
```

The class `traefik` shows `True` under `ACCEPTED`, so its controller works.

## 2. Create the Gateway

Save this as `gateway.yaml`:

```yaml
apiVersion: gateway.networking.k8s.io/v1
kind: Gateway
metadata:
  name: web
  namespace: shop
spec:
  gatewayClassName: traefik
  listeners:
    - name: http
      protocol: HTTP
      port: 80
```

## 3. Create the HTTPRoute

Save this as `route.yaml`:

```yaml
apiVersion: gateway.networking.k8s.io/v1
kind: HTTPRoute
metadata:
  name: shop
  namespace: shop
spec:
  parentRefs:
    - name: web
  hostnames:
    - shop.example.com
  rules:
    - matches:
        - path:
            type: PathPrefix
            value: /api
      backendRefs:
        - name: api
          port: 80
    - backendRefs:
        - name: store
          port: 80
```

Apply both files:

```bash
kubectl apply -f gateway.yaml -f route.yaml
```

A rule without `matches` accepts every path. The order of the rules does not matter, because the longest path wins.

## 4. Check the result

```bash
kubectl get gateway,httproute -n shop
curl -H 'Host: shop.example.com' http://localhost:30080/
curl -H 'Host: shop.example.com' http://localhost:30080/api
```

The first `curl` prints `store`, and the second prints `api`.

## Good to know

- There is no `kubectl create gateway`. In the exam, copy the examples from the Gateway API page of the Kubernetes documentation.
- `kubectl explain httproute.spec.rules --recursive` shows the fields.
- When a route does not work, read the conditions in `kubectl describe httproute shop -n shop`. `Accepted` is about the Gateway, and `ResolvedRefs` is about the Services.
- A Gateway accepts only routes from its own namespace, unless its listener has `allowedRoutes`.

## Read more

- [Gateway API](https://kubernetes.io/docs/concepts/services-networking/gateway/)
- [HTTP routing](https://gateway-api.sigs.k8s.io/guides/http-routing/)
