# Repair a node that is NotReady

There are two problems on `cka-w1`: the kubelet service is disabled, and its configuration has a wrong path.

## 1. Look at the node

```bash
kubectl get nodes
kubectl describe node cka-w1
```

The conditions say `Kubelet stopped posting node status`. The kubelet reports the state of the node, so it is the first thing to look at.

`kubectl get pods -n shop` can still show the Pods as `1/1 Running`. This is the last state that the node reported, not the current one. The control plane marks the Pods as not ready, so the Deployment shows `0/2`. After about 5 minutes, it also starts to replace them.

## 2. Look at the kubelet

Open a shell with `seatrials ssh cka-w1`, and then:

```bash
systemctl status kubelet
```

The service is `inactive (dead)` and `disabled`. Enable it and start it:

```bash
sudo systemctl enable --now kubelet
systemctl status kubelet
```

It is now enabled, but it stops again after each start.

## 3. Read the log

```bash
sudo journalctl -u kubelet --no-pager | tail -20
```

The log says that the kubelet can not load the client CA file `/etc/kubernetes/pki/ca-cert.crt`. Look at the files in that folder:

```bash
ls /etc/kubernetes/pki
```

The file is called `ca.crt`.

## 4. Correct the configuration

Edit `/var/lib/kubelet/config.yaml` and set the right path:

```yaml
authentication:
  x509:
    clientCAFile: /etc/kubernetes/pki/ca.crt
```

```bash
sudo systemctl restart kubelet
```

## 5. Confirm

```bash
kubectl get nodes
kubectl get pods -n shop
```

The node is `Ready` in a few seconds. `systemctl is-enabled kubelet` must say `enabled`, or the problem comes back after a restart.

## Read more

- [Troubleshooting clusters](https://kubernetes.io/docs/tasks/debug/debug-cluster/)
- [Troubleshooting kubeadm](https://kubernetes.io/docs/setup/production-environment/tools/kubeadm/troubleshooting-kubeadm/)
