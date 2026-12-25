# kube-proxy had no Pods

The DaemonSet `kube-proxy` had the node selector `kubernetes.io/os=linux-server`, which no node has. Without kube-proxy, a node does not learn about new Services. The older ones still worked, because their rules stay on the node.

1. The Pod answers, and the Service does not:

```bash
kubectl get pods,service -n tidepool -o wide
kubectl exec -n tidepool deployment/client -- wget -qO- -T 3 http://<the IP of a web Pod>
```

2. The DaemonSet wants 0 Pods:

```bash
kubectl get daemonsets -n kube-system
kubectl get nodes --show-labels
```

3. Correct the selector:

```bash
kubectl patch daemonset kube-proxy -n kube-system -p '{"spec":{"template":{"spec":{"nodeSelector":{"kubernetes.io/os":"linux"}}}}}'
```

Read more: [Debug Services](https://kubernetes.io/docs/tasks/debug/debug-application/debug-service/)
