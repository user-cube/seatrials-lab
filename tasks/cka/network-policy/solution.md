# Let only the right Pods reach a database

`default-deny` chooses every Pod in `shop` and allows no incoming traffic. Policies only allow, and they add up, so a second policy can open a way to `db` without touching the first one.

Run every command on `lab-cp`.

## 1. Look at what is there

```bash
kubectl get networkpolicy -n shop
kubectl get pods -n shop --show-labels
kubectl get namespace monitoring --show-labels
```

The Pods have the label `app` with the name of their Deployment. Every namespace has the label `kubernetes.io/metadata.name` with its own name.

## 2. Write the policy

Save this as `db-access.yaml`:

```yaml
apiVersion: networking.k8s.io/v1
kind: NetworkPolicy
metadata:
  name: db-access
  namespace: shop
spec:
  podSelector:
    matchLabels:
      app: db
  policyTypes: [Ingress]
  ingress:
    - from:
        - podSelector:
            matchLabels:
              app: api
        - namespaceSelector:
            matchLabels:
              kubernetes.io/metadata.name: monitoring
      ports:
        - protocol: TCP
          port: 80
```

```bash
kubectl apply -f db-access.yaml
```

The two items under `from` each start with `-`, so either one is enough. A `podSelector` and a `namespaceSelector` in the **same** item must both match: that would allow only Pods with `app: api` inside `monitoring`.

A `podSelector` alone in `from` means Pods in the namespace of the policy, here `shop`.

## 3. Confirm

```bash
kubectl exec -n shop deploy/api -- wget -qO- -T 2 db
kubectl exec -n monitoring deploy/probe -- wget -qO- -T 2 db.shop
kubectl exec -n shop deploy/web -- wget -qO- -T 2 db
kubectl exec -n other deploy/probe -- wget -qO- -T 2 db.shop
```

The first two show the nginx page. The last two end with `download timed out`.

## Read more

- [Network Policies](https://kubernetes.io/docs/concepts/services-networking/network-policies/)
