# Schedule Pods on a dedicated node

There are two problems: the Pods do not tolerate the taint of `cka-w1`, and each one asks for more CPU than a node has.

Run every command on `cka-cp`.

## 1. Read the events

```bash
kubectl get pods -n batch
kubectl describe pod -n batch -l app=report --show-events
```

With more than one Pod, `kubectl describe` hides the events, unless you add `--show-events`.

The event `FailedScheduling` lists why each node was refused: `untolerated taint {dedicated: reports}`, `Insufficient cpu`, and the taint of the control plane.

## 2. Look at the node

```bash
kubectl describe node cka-w1 | grep -A3 -E 'Taints|Labels'
kubectl get node cka-w1 -o jsonpath='{.status.allocatable.cpu}'
```

`cka-w1` has the taint `dedicated=reports:NoSchedule` and the label `workload=reports`. It has 2 CPUs, and the Pods request 4.

The `nodeSelector` already sends the Pods to `cka-w1`. A toleration only lets them in. Both are needed to keep them there and nowhere else.

## 3. Change the Deployment

```bash
kubectl edit deployment report -n batch
```

```yaml
spec:
  template:
    spec:
      nodeSelector:
        workload: reports
      tolerations:
        - key: dedicated
          operator: Equal
          value: reports
          effect: NoSchedule
      containers:
        - name: report
          image: nginx:alpine
          resources:
            requests:
              cpu: 250m
              memory: 256Mi
            limits:
              memory: 256Mi
```

## 4. Confirm

```bash
kubectl get pods -n batch -o wide
```

Both Pods are `Running` on `cka-w1`.

## Read more

- [Taints and Tolerations](https://kubernetes.io/docs/concepts/scheduling-eviction/taint-and-toleration/)
- [Assigning Pods to Nodes](https://kubernetes.io/docs/concepts/scheduling-eviction/assign-pod-node/)
- [Resource Management for Pods and Containers](https://kubernetes.io/docs/concepts/configuration/manage-resources-containers/)
