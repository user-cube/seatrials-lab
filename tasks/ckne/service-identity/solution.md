# Accept only one ServiceAccount in an application

In the mesh, each Pod has a certificate with the name of its ServiceAccount. The proxy of `ledger` reads it, so nobody can pretend to be another application, not even with the same address.

Run every command on `lab-cp`.

## 1. See the identities

```bash
kubectl get pods -n bank -o custom-columns=POD:.metadata.name,ACCOUNT:.spec.serviceAccountName
kubectl exec -n bank deploy/batch -c nginx -- curl -s -o /dev/null -w '%{http_code}\n' http://ledger
```

`batch` gets a `200`, and it should not.

## 2. Create the policy

```bash
kubectl apply -f - <<'EOF'
apiVersion: security.istio.io/v1
kind: AuthorizationPolicy
metadata:
  name: ledger
  namespace: bank
spec:
  selector:
    matchLabels:
      app: ledger
  action: ALLOW
  rules:
    - from:
        - source:
            principals: [cluster.local/ns/bank/sa/web]
      to:
        - operation:
            methods: [GET]
EOF
```

- `selector` chooses the Pods that the policy protects. Without it, it is for the whole namespace
- `principals` is the identity: the domain of the mesh, the namespace and the ServiceAccount
- When a Pod has a policy with `ALLOW`, everything that no rule accepts is refused

## 3. Confirm

It takes some seconds: the proxy needs the policy, and a connection that was already open keeps the old rules for a moment.

```bash
sleep 15
kubectl exec -n bank deploy/web -c nginx -- curl -s -o /dev/null -w '%{http_code}\n' http://ledger
kubectl exec -n bank deploy/web -c nginx -- curl -s -o /dev/null -w '%{http_code}\n' -X POST http://ledger
kubectl exec -n bank deploy/batch -c nginx -- curl -s -o /dev/null -w '%{http_code}\n' http://ledger
kubectl exec -n bank deploy/batch -c nginx -- curl -s -o /dev/null -w '%{http_code}\n' http://web
```

The answers are `200`, `403`, `403` and `200`.

## Good to know

- The identity comes from mTLS. A Pod without a proxy has none, so this policy refuses it.
- A policy with `action: DENY` comes before the ones with `ALLOW`.
- An `ALLOW` policy with no rules refuses everything. Many teams start a namespace with it, and then open what they need.
- A NetworkPolicy works with labels and ports, and does not know the methods of HTTP. Use both: one stops the packet, and the other reads the request.
- The reason of a `403` is in the log of the proxy: `kubectl logs -n bank deploy/ledger -c istio-proxy`.

## Read more

- [Istio: Authorization Policy](https://istio.io/latest/docs/reference/config/security/authorization-policy/)
- [Istio: Security](https://istio.io/latest/docs/concepts/security/)
