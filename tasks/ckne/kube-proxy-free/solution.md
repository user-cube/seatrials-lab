# Replace kube-proxy with Cilium

A Service has no program behind its address. Something on each node must change that address to the one of a Pod. `kube-proxy` does it with iptables, and Cilium can do it with eBPF.

## 1. See how it is now

On `lab-cp`:

```bash
kubectl get daemonset -n kube-system
kubectl exec -n kube-system ds/cilium -c cilium-agent -- cilium-dbg status | grep KubeProxyReplacement
sudo iptables-save | grep -c KUBE-SVC
```

The replacement is `False`.

## 2. Turn it on in Cilium

On `lab-cp`:

```bash
cilium upgrade --version 1.20.6 --reuse-values \
  --set kubeProxyReplacement=true \
  --set k8sServiceHost=10.110.0.11 \
  --set k8sServicePort=6443
```

- `--reuse-values` keeps the other settings of Cilium
- `k8sServiceHost` is the address of the API server. Cilium normally uses the Service `kubernetes`. Without `kube-proxy`, this Service only works after Cilium starts, so Cilium can not need it

Wait for the new Pods:

```bash
kubectl rollout status daemonset cilium -n kube-system
```

## 3. Remove kube-proxy

On `lab-cp`:

```bash
kubectl delete daemonset kube-proxy -n kube-system
kubectl delete configmap kube-proxy -n kube-system
```

If the ConfigMap stays, the next update with `kubeadm` installs `kube-proxy` again.

## 4. Remove its rules

`kube-proxy` leaves its rules on the node when it stops. On `lab-cp`:

```bash
sudo iptables-save | grep -v KUBE | sudo iptables-restore
```

On `lab-w1`:

```bash
sudo iptables-save | grep -v KUBE | sudo iptables-restore
```

## 5. Confirm

On `lab-cp`:

```bash
kubectl exec -n kube-system ds/cilium -c cilium-agent -- cilium-dbg status | grep KubeProxyReplacement
kubectl exec -n kube-system ds/cilium -c cilium-agent -- cilium-dbg service list
curl -s http://10.110.0.12:30080 | grep title
```

The replacement is `True`, the list has the Services, and the port `30080` still answers.

## Good to know

- Open connections break in the change, so do this in a quiet hour.
- In a new cluster, `kubeadm init --skip-phases=addon/kube-proxy` never installs it.
- `kube-proxy` can also use `nftables`, with `mode: nftables` in its ConfigMap. It is faster than iptables in clusters with many Services.
- `kubectl get --raw /readyz` works even when no Service does, because it goes straight to the API server.

## Read more

- [Cilium: Kubernetes Without kube-proxy](https://docs.cilium.io/en/stable/network/kubernetes/kubeproxy-free/)
- [Virtual IPs and Service Proxies](https://kubernetes.io/docs/reference/networking/virtual-ips/)
