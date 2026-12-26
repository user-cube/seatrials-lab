# Send the outgoing traffic through an egress gateway

The request makes two trips: from the Pod to the egress gateway, and from the gateway to the partner. One VirtualService has a rule for each trip.

Run every command on `lab-cp`.

## 1. See where the traffic goes now

```bash
kubectl get serviceentry partner -n shop -o yaml
kubectl exec -n shop deploy/web -c nginx -- curl -s http://partner.example.com
kubectl logs -n istio-system deploy/istio-egressgateway --tail=5
```

`web` gets the answer, and the gateway has no line about it.

## 2. Create the Gateway and the VirtualService

```bash
kubectl apply -f - <<'EOF'
apiVersion: networking.istio.io/v1
kind: Gateway
metadata:
  name: partner
  namespace: shop
spec:
  selector:
    istio: egressgateway
  servers:
    - port:
        number: 80
        name: http
        protocol: HTTP
      hosts: [partner.example.com]
---
apiVersion: networking.istio.io/v1
kind: VirtualService
metadata:
  name: partner
  namespace: shop
spec:
  hosts: [partner.example.com]
  gateways: [mesh, partner]
  http:
    - match:
        - gateways: [mesh]
          port: 80
      route:
        - destination:
            host: istio-egressgateway.istio-system.svc.cluster.local
            port:
              number: 80
    - match:
        - gateways: [partner]
          port: 80
      route:
        - destination:
            host: partner.example.com
            port:
              number: 80
EOF
```

- The Gateway opens the port `80` of the egress gateway for this host. The label is `istio: egressgateway`
- `mesh` is a reserved word: the proxies of all the Pods. The first rule is for them
- The second rule is for the egress gateway, which sends the request to the real address

## 3. Confirm

```bash
sleep 5
kubectl exec -n shop deploy/web -c nginx -- curl -s http://partner.example.com
sleep 2
kubectl logs -n istio-system deploy/istio-egressgateway --tail=1
```

The answer is the same, and now the gateway has a line for the request.

## Good to know

- The ServiceEntry is still necessary: without it, the gateway does not know the address of the partner.
- This sends the traffic through the gateway, but does not stop a Pod that goes around its proxy. A NetworkPolicy that allows outgoing traffic only from the gateway does that.
- With HTTPS from the application, the gateway cannot see the path. Use `tls` in place of `http` in the VirtualService, a match on `sniHosts`, and the mode `PASSTHROUGH` in the Gateway.
- The partner sees only the address of the nodes where the gateway runs, so its firewall can have a short list.

## Read more

- [Istio: Egress Gateways](https://istio.io/latest/docs/tasks/traffic-management/egress/egress-gateway/)
- [Istio: Accessing External Services](https://istio.io/latest/docs/tasks/traffic-management/egress/egress-control/)
