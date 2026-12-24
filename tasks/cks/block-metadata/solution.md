# Keep the Pods away from the metadata of the cloud

A NetworkPolicy only allows. It has no rule that blocks one address, so allow every address, and take that one out with `except`.

Run every command on `lab-cp`.

## 1. Create the policy

```bash
kubectl apply -f - <<'EOF'
apiVersion: networking.k8s.io/v1
kind: NetworkPolicy
metadata:
  name: block-metadata
  namespace: cloud
spec:
  podSelector: {}
  policyTypes: [Egress]
  egress:
    - to:
        - ipBlock:
            cidr: 0.0.0.0/0
            except:
              - 169.254.169.254/32
EOF
```

| Field | Why |
|---|---|
| `podSelector: {}` | Selects every Pod of the namespace, also the new ones |
| `policyTypes: [Egress]` | Only the traffic that leaves the Pods |
| `cidr: 0.0.0.0/0` | Every address |
| `except` | Without this one. `/32` is one address |

## 2. Confirm

```bash
kubectl exec -n cloud deploy/web -- wget -qO- -T 2 169.254.169.254/latest/meta-data/role
kubectl exec -n cloud deploy/web -- wget -qO- -T 2 api.data
```

The first one ends with `download timed out`. The second shows the page of `nginx`, so DNS works too.

## Good to know

- Without `policyTypes`, the policy also has the type `Ingress`. With no `ingress` rules, nobody could connect to the Pods.
- The policies of a namespace add up. If another policy allows the address, the Pods can connect to it again.
- `except` must be inside the range of `cidr`.
- The policy does not stop a Pod with `hostNetwork: true`. That Pod uses the network of the node.
- Most clouds can also protect the service itself, such as with a limit of hops. Use both.

## Read more

- [Network Policies](https://kubernetes.io/docs/concepts/services-networking/network-policies/)
- [Securing a Cluster](https://kubernetes.io/docs/tasks/administer-cluster/securing-a-cluster/)
