# Connect the mesh to an application on two machines

A ServiceEntry adds a name to the list of services that Istio knows. After that, the proxies treat it as any other service: they divide the requests, count them, and accept rules for it.

Run every command on `lab-cp`.

## 1. See the problem

```bash
curl http://10.110.0.12:9000
kubectl get configmap istio -n istio-system -o yaml | grep -A 1 outboundTrafficPolicy
```

The machine answers to the node. The mode `REGISTRY_ONLY` is why the Pods can not use it.

## 2. Create the ServiceEntry

```bash
kubectl apply -f - <<'EOF'
apiVersion: networking.istio.io/v1
kind: ServiceEntry
metadata:
  name: billing
  namespace: shop
spec:
  hosts: [billing.internal]
  exportTo: ["."]
  location: MESH_EXTERNAL
  resolution: STATIC
  ports:
    - number: 80
      name: http
      protocol: HTTP
      targetPort: 9000
  endpoints:
    - address: 10.110.0.11
    - address: 10.110.0.12
EOF
```

- `resolution: STATIC` uses the addresses of `endpoints`. With `DNS`, the proxy asks the DNS for them
- `number` is the port for the clients, and `targetPort` is the one of the machines
- `exportTo: ["."]` shows it only in its own namespace. The default is `*`, all of them
- `MESH_EXTERNAL` says that the other side has no proxy, so Istio does not use mutual TLS

## 3. Confirm

```bash
sleep 5
kubectl exec -n shop deploy/web -c nginx -- sh -c 'for i in $(seq 6); do curl -s http://billing.internal; done'
kubectl exec -n blog deploy/web -c nginx -- curl -s -m 5 http://billing.internal
```

The answers come from `lab-cp` and `lab-w1`, and `blog` gets nothing.

## Good to know

- The name of a ServiceEntry does not enter the DNS of the cluster. Here it works because the proxies answer the queries: `ISTIO_META_DNS_CAPTURE` is on in this mesh. Without it, you need a name in the DNS.
- A WorkloadEntry describes one machine, with its address, its labels and its identity. With `workloadSelector` in place of `endpoints`, the ServiceEntry takes the machines by label, and also Pods.
- When the machine runs the proxy of Istio too, use `MESH_INTERNAL`. Then the traffic has mutual TLS.
- A DestinationRule and a VirtualService work with this host too, such as for a timeout.

## Read more

- [Istio: Service Entry](https://istio.io/latest/docs/reference/config/networking/service-entry/)
- [Istio: Workload Entry](https://istio.io/latest/docs/reference/config/networking/workload-entry/)
