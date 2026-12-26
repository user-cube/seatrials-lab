# Share a cluster between teams

A namespace is only a name. The quota, the network policy and the permissions make it a place of its own.

Run every command on `lab-cp`.

## 1. Limit what the namespace uses

```bash
kubectl apply -f - <<'EOF'
apiVersion: v1
kind: ResourceQuota
metadata:
  name: compute
  namespace: blue
spec:
  hard:
    requests.cpu: "1"
    requests.memory: 1Gi
---
apiVersion: v1
kind: ResourceQuota
metadata:
  name: important
  namespace: blue
spec:
  hard:
    pods: "2"
  scopeSelector:
    matchExpressions:
      - scopeName: PriorityClass
        operator: In
        values: [important]
---
apiVersion: v1
kind: LimitRange
metadata:
  name: defaults
  namespace: blue
spec:
  limits:
    - type: Container
      defaultRequest:
        cpu: 50m
        memory: 64Mi
EOF
```

- With a quota for `requests.cpu` and `requests.memory`, a Pod without requests is refused. The LimitRange gives them, so nobody has to change a manifest
- A quota with `scopeSelector` counts only some Pods, here the ones with the PriorityClass `important`

## 2. Limit who reaches it

```bash
kubectl apply -f - <<'EOF'
apiVersion: networking.k8s.io/v1
kind: NetworkPolicy
metadata:
  name: tenant
  namespace: blue
spec:
  podSelector: {}
  policyTypes: [Ingress]
  ingress:
    - from:
        - podSelector: {}
        - namespaceSelector:
            matchLabels:
              kubernetes.io/metadata.name: monitoring
EOF
```

There are two items in `from`, each with its own `-`: one or the other is enough. In only one item, a Pod would need both.

## 3. Give the permissions to the team

```bash
kubectl create rolebinding team-blue -n blue --clusterrole=edit --group=team-blue
```

A RoleBinding with the ClusterRole `edit` gives its permissions only in this namespace. `edit` can read the quotas, but not change them.

## 4. Confirm

```bash
kubectl describe quota -n blue
kubectl exec -n green deploy/web -- curl -s -m 3 http://web.blue || echo blocked
kubectl auth can-i create deployments -n blue --as=ana --as-group=team-blue
kubectl auth can-i create deployments -n green --as=ana --as-group=team-blue
```

## Good to know

- The quota counts the new Pods. The ones that run already stay, also when they have no requests.
- Without a limit, a team could give a high priority to everything, and take the place of the others.
- For teams that do not trust each other, a namespace is not enough: use a cluster, or a virtual cluster, for each one.
- Put all of this in a template or in a policy, so that each new namespace has it.

## Read more

- [Kubernetes: Resource Quotas](https://kubernetes.io/docs/concepts/policy/resource-quotas/)
- [Kubernetes: Multi-tenancy](https://kubernetes.io/docs/concepts/security/multi-tenancy/)
