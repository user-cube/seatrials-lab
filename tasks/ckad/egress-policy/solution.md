# Limit where an application can connect

A NetworkPolicy with `Egress` limits the connections that its Pods open. As soon as one policy selects a Pod for egress, everything that no rule allows is blocked. That includes DNS.

Run every command on `lab-cp`.

## 1. Find the labels

```bash
kubectl get pods -n store --show-labels
```

The Pods have `app=web`, `app=api` and `app=db`.

## 2. Create the policy

Save this as `web-egress.yaml`:

```yaml
apiVersion: networking.k8s.io/v1
kind: NetworkPolicy
metadata:
  name: web-egress
  namespace: store
spec:
  podSelector:
    matchLabels:
      app: web
  policyTypes:
    - Egress
  egress:
    - to:
        - podSelector:
            matchLabels:
              app: api
      ports:
        - protocol: TCP
          port: 80
    - ports:
        - protocol: UDP
          port: 53
        - protocol: TCP
          port: 53
```

```bash
kubectl apply -f web-egress.yaml
```

There are two rules, each with its own `-`. The first allows port 80, only to the Pods of `api`. The second has no `to`, so it allows port 53 to every address.

## 3. Test it

```bash
kubectl exec -n store deploy/web -- wget -qO- -T 2 api
kubectl exec -n store deploy/web -- wget -qO- -T 2 db
kubectl exec -n store deploy/api -- wget -qO- -T 2 db
```

The first and the last one print a page. The second one ends with `download timed out`. If it says `bad address`, DNS does not work: look at the second rule.

## Good to know

- With only `Egress` in `policyTypes`, incoming traffic stays as it was. With `Ingress` there too and no `ingress` rules, nothing could connect to `web`.
- The answers to a connection that is allowed always pass, so `api` needs no policy.
- To allow DNS only to the cluster, add a `to` with a `namespaceSelector` for `kubernetes.io/metadata.name: kube-system` to the second rule.
- `to` and `ports` in the same rule both have to match. In two rules, one of them is enough.

## Read more

- [Network Policies](https://kubernetes.io/docs/concepts/services-networking/network-policies/)
