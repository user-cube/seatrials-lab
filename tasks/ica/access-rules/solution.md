# Close a namespace and open only what is necessary

A policy with nothing inside closes the namespace. Each of the other policies opens one thing, and one more closes a path for everybody.

Run every command on `lab-cp`.

## 1. See who is who

```bash
kubectl get pods -n shop -o custom-columns=POD:.metadata.name,ACCOUNT:.spec.serviceAccountName --no-headers
kubectl get namespace monitoring --show-labels
```

The identity of a Pod is its ServiceAccount: `cluster.local/ns/shop/sa/web`.

## 2. Create the policies

```bash
kubectl apply -f - <<'EOF'
apiVersion: security.istio.io/v1
kind: AuthorizationPolicy
metadata:
  name: nothing
  namespace: shop
spec: {}
---
apiVersion: security.istio.io/v1
kind: AuthorizationPolicy
metadata:
  name: orders
  namespace: shop
spec:
  selector:
    matchLabels:
      app: orders
  action: ALLOW
  rules:
    - from:
        - source:
            principals: [cluster.local/ns/shop/sa/web]
      to:
        - operation:
            methods: [GET, POST]
---
apiVersion: security.istio.io/v1
kind: AuthorizationPolicy
metadata:
  name: metrics
  namespace: shop
spec:
  action: ALLOW
  rules:
    - from:
        - source:
            namespaces: [monitoring]
      to:
        - operation:
            methods: [GET]
            paths: [/metrics]
---
apiVersion: security.istio.io/v1
kind: AuthorizationPolicy
metadata:
  name: orders-debug
  namespace: shop
spec:
  selector:
    matchLabels:
      app: orders
  action: DENY
  rules:
    - to:
        - operation:
            paths: [/debug*]
EOF
```

- `spec: {}` has the action `ALLOW` and no rules. Nothing matches, so nobody enters. Without a `selector`, it is for the whole namespace
- `principals` is the identity, and `namespaces` accepts every identity of a namespace. Both need mutual TLS
- Istio reads the `DENY` policies first. A request that matches one is refused, and no `ALLOW` changes that

## 3. Confirm

```bash
sleep 5
kubectl exec -n shop deploy/web -c nginx -- curl -s -o /dev/null -w '%{http_code}\n' -X POST http://orders/list
kubectl exec -n shop deploy/web -c nginx -- curl -s -o /dev/null -w '%{http_code}\n' http://orders/debug/vars
kubectl exec -n shop deploy/batch -c nginx -- curl -s -o /dev/null -w '%{http_code}\n' http://orders/list
kubectl exec -n monitoring deploy/collector -c nginx -- curl -s -o /dev/null -w '%{http_code}\n' http://payments.shop/metrics
```

The codes are `200`, `403`, `403` and `200`.

## Good to know

- Istio reads the policies in this order: `CUSTOM`, `DENY`, `ALLOW`. With no `ALLOW` policy for the Pod, everything enters. With one, only what matches.
- `rules: []` allows nothing, and `rules: [{}]` allows everything. They look the same.
- A policy without a `selector` in `istio-system` is for the whole mesh.
- A `*` can be only at the start or at the end of a value: `/debug*` or `*/info`.
- `istioctl x authz check <pod> -n shop` shows the rules that a proxy has.

## Read more

- [Istio: Authorization Policy](https://istio.io/latest/docs/reference/config/security/authorization-policy/)
- [Istio: HTTP Traffic](https://istio.io/latest/docs/tasks/security/authorization/authz-http/)
