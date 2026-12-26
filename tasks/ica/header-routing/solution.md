# Choose the version of an application by header and path

The DestinationRule gives a name to each group of Pods, a subset. The VirtualService chooses the subset for each request.

Run every command on `lab-cp`.

## 1. See the versions

```bash
kubectl get pods -n shop --show-labels
kubectl exec -n shop deploy/web -c nginx -- sh -c 'for i in 1 2 3 4 5 6; do curl -s http://reviews; done'
```

The answers come from the three versions.

## 2. Create the two objects

```bash
kubectl apply -f - <<'EOF'
apiVersion: networking.istio.io/v1
kind: DestinationRule
metadata:
  name: reviews
  namespace: shop
spec:
  host: reviews
  subsets:
    - name: v1
      labels: {version: v1}
    - name: v2
      labels: {version: v2}
    - name: v3
      labels: {version: v3}
---
apiVersion: networking.istio.io/v1
kind: VirtualService
metadata:
  name: reviews
  namespace: shop
spec:
  hosts: [reviews]
  http:
    - match:
        - uri:
            prefix: /next
      route:
        - destination:
            host: reviews
            subset: v3
    - match:
        - headers:
            x-group:
              exact: beta
      route:
        - destination:
            host: reviews
            subset: v2
    - route:
        - destination:
            host: reviews
            subset: v1
EOF
```

- The rules are read in order, and the first match wins. `/next` goes first, because it wins over the header
- Two conditions in the same item of `match` must both be true. In two items, one is enough
- The last rule has no `match`, so it takes the rest

## 3. Confirm

```bash
sleep 5
kubectl exec -n shop deploy/web -c nginx -- curl -s http://reviews
kubectl exec -n shop deploy/web -c nginx -- curl -s -H 'x-group: beta' http://reviews
kubectl exec -n shop deploy/web -c nginx -- curl -s -H 'x-group: beta' http://reviews/next/1
```

The versions are `v1`, `v2` and `v3`.

## Good to know

- A VirtualService with a subset that no DestinationRule has gives a `503`. `istioctl analyze` says which one is missing.
- The proxy of the client chooses the version. A client outside the mesh reaches any of them.
- `exact`, `prefix` and `regex` are the three ways to match a text. The names of the headers must be in lowercase.
- Without the last rule, a request that matches nothing gets a `404`.
- `istioctl proxy-config routes deploy/web -n shop --name 80 -o json` shows the rules as the proxy has them.

## Read more

- [Istio: Request Routing](https://istio.io/latest/docs/tasks/traffic-management/request-routing/)
- [Istio: Virtual Service](https://istio.io/latest/docs/reference/config/networking/virtual-service/)
