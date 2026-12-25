# A taint kept the Pods away

The nodes that run your Pods had the taint `maintenance=true:NoSchedule`. A Pod without a toleration for it gets no node.

1. The events name the taint:

```bash
kubectl describe pods -n tidepool --show-events
kubectl get nodes -o custom-columns='NAME:.metadata.name,TAINTS:.spec.taints[*].key'
```

2. Take it away from each node that has it. The minus sign at the end removes a taint:

```bash
kubectl taint nodes --all maintenance-
```

`kubectl` says `not found` for the nodes that did not have it.

Read more: [Taints and tolerations](https://kubernetes.io/docs/concepts/scheduling-eviction/taint-and-toleration/)
