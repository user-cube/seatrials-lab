# The Service of the DNS had no Pods behind it

The Service `kube-dns` had the selector `k8s-app=coredns`, but the Pods of CoreDNS have the label `k8s-app=kube-dns`. So no Pod got the questions, and no name worked.

1. The address works, and the name does not:

```bash
kubectl get service web -n tidepool
kubectl exec -n tidepool deployment/client -- wget -qO- -T 3 http://web
kubectl exec -n tidepool deployment/client -- wget -qO- -T 3 http://<the CLUSTER-IP of web>
```

2. The Service of the DNS has no endpoints:

```bash
kubectl get endpointslices -n kube-system
kubectl get service kube-dns -n kube-system -o jsonpath='{.spec.selector}{"\n"}'
kubectl get pods -n kube-system --show-labels | grep coredns
```

3. Give the Service the label that the Pods have:

```bash
kubectl patch service kube-dns -n kube-system -p '{"spec":{"selector":{"k8s-app":"kube-dns"}}}'
```

Read more: [Debugging DNS resolution](https://kubernetes.io/docs/tasks/administer-cluster/dns-debugging-resolution/)
