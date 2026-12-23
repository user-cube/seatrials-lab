# Repair name resolution in the cluster

There are two problems: CoreDNS has no Pods, and its configuration answers for the wrong domain.

Run every command on `lab-cp`.

## 1. Look at CoreDNS

Pods send their questions to the Service `kube-dns`, and CoreDNS answers behind it.

```bash
kubectl get deployment coredns -n kube-system
kubectl get endpointslices -n kube-system -l kubernetes.io/service-name=kube-dns
```

The Deployment has `0/0` Pods, so the Service has no endpoints. Scale it back:

```bash
kubectl scale deployment coredns -n kube-system --replicas=2
kubectl rollout status deployment coredns -n kube-system
```

## 2. Test again

```bash
kubectl exec -n shop deploy/client -- nslookup kubernetes.io
kubectl exec -n shop deploy/client -- nslookup web.shop.svc.cluster.local
```

Names outside the cluster work now. Names of Services still fail with `NXDOMAIN`.

## 3. Read the configuration

```bash
kubectl get configmap coredns -n kube-system -o yaml
```

The plugin `kubernetes` answers for `cluster.lan`. The domain of the cluster is `cluster.local`: it is in the `search` line of the `/etc/resolv.conf` of every Pod.

```bash
kubectl exec -n shop deploy/client -- cat /etc/resolv.conf
```

## 4. Correct it

```bash
kubectl edit configmap coredns -n kube-system
```

Change only `cluster.lan` in this line, and leave the rest of the file as it is:

```
kubernetes cluster.local in-addr.arpa ip6.arpa {
```

CoreDNS reloads its configuration by itself within about 30 seconds, through the plugin `reload`. To apply it at once, restart it:

```bash
kubectl rollout restart deployment coredns -n kube-system
```

## 5. Confirm

```bash
kubectl exec -n shop deploy/client -- nslookup web.shop.svc.cluster.local
kubectl exec -n shop deploy/client -- nslookup web
```

## Read more

- [Debugging DNS Resolution](https://kubernetes.io/docs/tasks/administer-cluster/dns-debugging-resolution/)
- [DNS for Services and Pods](https://kubernetes.io/docs/concepts/services-networking/dns-pod-service/)
