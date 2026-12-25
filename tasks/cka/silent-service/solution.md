# Repair a new Service that does not answer

kube-proxy does not start, because its configuration has a mode that does not exist. The network rules that it wrote before are still on the nodes, so the older Services work. Nobody writes the rules of the new ones.

Run every command on `lab-cp`.

## 1. Look at the Service

```bash
kubectl get service,endpointslices -n shop
kubectl get pods -n shop -o wide
```

`orders` has the address of its Pod in its EndpointSlice, so the labels and the port are right. Try the Pod without the Service:

```bash
kubectl exec -n shop deploy/web -- wget -qO- -T 3 http://<address of the Pod of orders>
```

It answers. The Pod and the network between Pods work, and only the address of the Service does not. kube-proxy is the one that makes it work.

## 2. Look at kube-proxy

```bash
kubectl get pods -n kube-system -l k8s-app=kube-proxy
kubectl logs -n kube-system -l k8s-app=kube-proxy
```

The Pods are in `CrashLoopBackOff`. The log complains about the mode `iptable`, and lists the ones that it knows.

## 3. Correct the configuration

It is in a ConfigMap:

```bash
kubectl edit configmap kube-proxy -n kube-system
```

Change `mode: iptable` to `mode: iptables`, and save.

The Pods read the file only when they start, so start them again:

```bash
kubectl rollout restart daemonset kube-proxy -n kube-system
kubectl rollout status daemonset kube-proxy -n kube-system
```

## 4. Confirm

```bash
kubectl exec -n shop deploy/web -- wget -qO- -T 3 orders
```

## Read more

- [Debug Services](https://kubernetes.io/docs/tasks/debug/debug-application/debug-service/)
- [Virtual IPs and Service proxies](https://kubernetes.io/docs/reference/networking/virtual-ips/)
