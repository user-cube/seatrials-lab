# Give a namespace its own Pod addresses

Cilium can have many pools of addresses. A Pod uses the pool in the annotation of the Pod or of its namespace. Without one, it uses the pool `default`.

Run every command on `lab-cp`.

## 1. See the pools

```bash
kubectl get ciliumpodippools
kubectl get ciliumpodippool default -o yaml
kubectl get pods -n billing -o wide
```

## 2. Create the new pool

```bash
kubectl apply -f - <<'EOF'
apiVersion: cilium.io/v2alpha1
kind: CiliumPodIPPool
metadata:
  name: partners
spec:
  ipv4:
    cidrs:
      - 10.60.0.0/24
    maskSize: 27
EOF
```

`maskSize` is the size of the part that each node takes. A `/27` has 32 addresses, so this pool has 8 parts.

## 3. Use it in the namespace

```bash
kubectl annotate namespace billing ipam.cilium.io/ip-pool=partners
```

## 4. Make the Pods again

A Pod keeps its address until it is deleted, so the annotation is only for new Pods.

```bash
kubectl rollout restart deployment ledger -n billing
kubectl rollout status deployment ledger -n billing
```

## 5. Confirm

```bash
kubectl get pods -n billing -o wide
kubectl get pods -n shop -o wide
kubectl get ciliumnode lab-w1 -o jsonpath='{.spec.ipam.pools.allocated}'
```

The Pods of `billing` have addresses that start with `10.60.0.`, and the ones of `shop` start with `10.244.`. The last command shows the part that `lab-w1` took from each pool.

## Good to know

- `maskSize` can not change later. A pool can get more ranges, but do not remove one that a node uses.
- The first and the last address of each part are not for Pods, so a `/27` gives 30.
- Pools work only with `ipam.mode=multi-pool`. See the mode with `cilium config view | grep ipam`.
- If a pool has no free parts, the Pod stays in `ContainerCreating`, and the reason is in `kubectl describe pod`.
- In the other mode, `cluster-pool`, every Pod comes from the same ranges.

## Read more

- [Cilium: Multi-Pool](https://docs.cilium.io/en/stable/network/concepts/ipam/multi-pool/)
- [Cluster Networking](https://kubernetes.io/docs/concepts/cluster-administration/networking/)
