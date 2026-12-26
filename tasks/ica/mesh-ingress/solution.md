# Open an application to the outside with an ingress gateway

Two objects work together. The Gateway opens a port of the ingress gateway for a host. The VirtualService says where each request goes.

Run every command on `lab-cp`.

## 1. Find the label of the ingress gateway

```bash
kubectl get pods,services -n istio-system --show-labels | grep ingressgateway
```

The Pod has the label `istio=ingressgateway`. The Gateway uses it to choose the Pod.

## 2. Create the Gateway and the VirtualService

```bash
kubectl apply -f - <<'EOF'
apiVersion: networking.istio.io/v1
kind: Gateway
metadata:
  name: shop
  namespace: shop
spec:
  selector:
    istio: ingressgateway
  servers:
    - port:
        number: 80
        name: http
        protocol: HTTP
      hosts: [shop.example.com]
---
apiVersion: networking.istio.io/v1
kind: VirtualService
metadata:
  name: shop
  namespace: shop
spec:
  hosts: [shop.example.com]
  gateways: [shop]
  http:
    - match:
        - uri:
            prefix: /api/
      rewrite:
        uri: /
      route:
        - destination:
            host: api
            port:
              number: 8080
    - route:
        - destination:
            host: web
            port:
              number: 80
EOF
```

- `gateways` connects the VirtualService to the Gateway. Without it, the rules are only for the traffic inside the mesh
- The order counts: the first rule that matches wins. The rule without `match` goes last
- `rewrite` puts `/` in the place of `/api/`. With `prefix: /api` and the same rewrite, the application would get `//orders`

## 3. Confirm

```bash
sleep 5
curl -H 'Host: shop.example.com' http://lab-cp:30080/cart
curl -H 'Host: shop.example.com' http://lab-cp:30080/api/orders
curl -s -o /dev/null -w '%{http_code}\n' -H 'Host: other.example.com' http://lab-cp:30080
```

The answers are `web v1 /cart`, `api v1 /orders` and `404`.

## Good to know

- `istioctl analyze -n shop` finds the usual mistakes, such as a Gateway that does not exist or a selector that matches no Pod.
- A connection that is refused means that no Gateway opened the port. A `404` means that the port is open, but no rule matches the host or the path.
- In a VirtualService, a short name such as `api` is in the namespace of the VirtualService. The full name is safer: `api.shop.svc.cluster.local`.
- Istio also works with the Gateway API of Kubernetes. There, the Gateway creates its own proxy, and the rules are in an HTTPRoute.

## Read more

- [Istio: Ingress Gateways](https://istio.io/latest/docs/tasks/traffic-management/ingress/ingress-control/)
- [Istio: Virtual Service](https://istio.io/latest/docs/reference/config/networking/virtual-service/)
