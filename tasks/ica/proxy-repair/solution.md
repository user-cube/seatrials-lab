# Repair the proxies of three applications

The mutual TLS is the work of the proxy of the client. So the question is the same three times: does the Pod have a proxy, does the proxy know `ledger`, and does the traffic go through it?

Run every command on `lab-cp`.

## 1. See which Pods have a proxy

```bash
kubectl get pods -n shop
kubectl get deployment web -n shop -o yaml | grep inject
```

`web` shows `1/1`: it has no proxy. The label `sidecar.istio.io/inject: "false"` in its Pods says so, and wins over the label of the namespace.

```bash
kubectl patch deployment web -n shop --type=merge -p '{"spec":{"template":{"metadata":{"labels":{"sidecar.istio.io/inject":null}}}}}'
```

## 2. See what each proxy knows

```bash
istioctl proxy-config clusters deploy/cart -n shop | grep ledger || echo 'cart does not know ledger'
istioctl proxy-config clusters deploy/jobs -n shop | grep ledger
kubectl get sidecar cart -n shop -o yaml | grep -A 5 egress
```

The proxy of `cart` does not know `ledger`. The object Sidecar gives it only the namespaces `shop` and `istio-system`. Add `bank`:

```bash
kubectl patch sidecar cart -n shop --type=merge -p '{"spec":{"egress":[{"hosts":["./*","istio-system/*","bank/*"]}]}}'
```

## 3. See if the traffic goes through the proxy

`jobs` has a proxy, and the proxy knows `ledger`. So the traffic goes around it.

```bash
kubectl get deployment jobs -n shop -o yaml | grep traffic.sidecar
```

The annotation takes the port `80` out of the proxy. Remove it:

```bash
kubectl patch deployment jobs -n shop --type=merge -p '{"spec":{"template":{"metadata":{"annotations":{"traffic.sidecar.istio.io/excludeOutboundPorts":null}}}}}'
```

## 4. Confirm

```bash
kubectl rollout status deployment/web -n shop
kubectl rollout status deployment/jobs -n shop
sleep 5
for app in web cart jobs; do kubectl exec -n shop deploy/$app -c nginx -- curl -s http://ledger.bank; done
```

Each one gets `ledger v1 /`.

## Good to know

- `istioctl proxy-config` has the parts in the order of a request: `listeners`, `routes`, `clusters`, `endpoints`. Look at them in this order, and stop at the first one that is wrong.
- `istioctl proxy-status` says if the proxy has the last configuration. `STALE` means that it did not answer to `istiod`.
- For more detail in the log of one proxy: `istioctl proxy-config log deploy/cart -n shop --level http:debug`.
- An object Sidecar is useful in a large mesh: each proxy knows less, and uses less memory.

## Read more

- [Istio: Debugging Envoy and Istiod](https://istio.io/latest/docs/ops/diagnostic-tools/proxy-cmd/)
- [Istio: Sidecar](https://istio.io/latest/docs/reference/config/networking/sidecar/)
