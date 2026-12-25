# Make room for an application that does not fit

The Deployment `report` in the namespace `batch` reserves almost all the CPU of `lab-w1`, and uses almost none. The scheduler counts what the Pods ask for, not what they use, so for it the node is full.

Run every command on `lab-cp`.

## 1. Ask why the Pods wait

```bash
kubectl get pods -n shop
kubectl describe pods -n shop --show-events
```

The event says `Insufficient cpu` for one node, and that the other one has a taint that the Pods do not tolerate.

## 2. See who reserves the CPU

```bash
kubectl describe node lab-w1
```

Under `Allocated resources`, almost all the CPU is reserved. `Non-terminated Pods` shows by whom: the two Pods of `report`, in the namespace `batch`.

Do they need it? On `lab-w1`, `top` shows a node with almost nothing to do. In a cluster with the metrics server, `kubectl top pods -A` says the same.

## 3. Lower the request

```bash
kubectl set resources deployment report -n batch --requests=cpu=50m
kubectl rollout status deployment report -n batch
```

This changes only the CPU, and leaves the memory as it was. The rollout replaces the Pods, and each old one that stops leaves room for `checkout`.

## 4. Confirm

```bash
kubectl get pods -A -o wide
kubectl describe node lab-w1
```

All the Pods run on `lab-w1`.

## Read more

- [Resource management for Pods and containers](https://kubernetes.io/docs/concepts/configuration/manage-resources-containers/)
- [Node allocatable and Pod scheduling: troubleshooting](https://kubernetes.io/docs/concepts/configuration/manage-resources-containers/#my-pods-are-pending-with-event-message-failedscheduling)
