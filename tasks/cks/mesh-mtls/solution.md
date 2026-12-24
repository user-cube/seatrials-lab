# Encrypt the traffic between Pods with Istio

Istio puts a proxy in each Pod. The proxies talk to each other with mutual TLS: the traffic is encrypted, and each side shows a certificate. The application does not change.

Run every command on `lab-cp`.

## 1. Put the namespace in the mesh

```bash
kubectl label namespace bank istio-injection=enabled
```

Istio adds the proxy when a Pod is created. So create the Pods again:

```bash
kubectl rollout restart deployment -n bank
kubectl rollout status deployment web -n bank
kubectl rollout status deployment ledger -n bank
kubectl get pods -n bank
```

Now each Pod has `2/2` containers.

## 2. Accept only mutual TLS

By default, the proxies use mutual TLS with each other, but also accept connections without it. The mode `STRICT` refuses those:

```bash
kubectl apply -f - <<'EOF'
apiVersion: security.istio.io/v1
kind: PeerAuthentication
metadata:
  name: default
  namespace: bank
spec:
  mtls:
    mode: STRICT
EOF
```

With the name `default` and no `selector`, it is for every Pod of the namespace.

## 3. Confirm

```bash
kubectl exec -n outside deploy/client -- wget -qO- -T 3 ledger.bank
kubectl exec -n bank deploy/web -- wget -qO- -T 3 ledger.bank
```

The first one fails, with `Connection reset by peer`. The second shows the page of `nginx`.

## Good to know

- Do it in this order. With `STRICT` before the proxies, the Pods without a proxy could not connect to the ones that already have it.
- `PERMISSIVE` is the default mode. It accepts both, so you can move the applications one by one.
- For the whole mesh, create the PeerAuthentication in the namespace `istio-system`.
- Mutual TLS says who connects. To say what each one can do, use an AuthorizationPolicy.
- Cilium can also encrypt the traffic between nodes, with WireGuard, and without a proxy in each Pod.

## Read more

- [Istio: Mutual TLS Migration](https://istio.io/latest/docs/tasks/security/authentication/mtls-migration/)
- [Istio: PeerAuthentication](https://istio.io/latest/docs/reference/config/security/peer_authentication/)
