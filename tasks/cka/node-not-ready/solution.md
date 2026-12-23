# Repair a node that is NotReady

There are two problems on `lab-w1`: the kubelet service is disabled, and its configuration has a wrong path.

## 1. Look at the node

On `lab-cp`, as your own user, because `kubectl` is not set up for root:

```bash
kubectl get nodes
kubectl describe node lab-w1
```

The conditions say `Kubelet stopped posting node status`. The kubelet reports the state of the node, so it is the first thing to look at.

`kubectl get pods -n shop` can still show the Pods as `1/1 Running`. This is the last state that the node reported, not the current one. The control plane marks the Pods as not ready, so the Deployment shows `0/2`. After about 5 minutes, it also starts to replace them.

## 2. Look at the kubelet of lab-w1

The broken kubelet is the one of `lab-w1`. From your computer, open a shell there:

```bash
seatrials ssh lab-w1
```

Steps 2, 3 and 4 run on `lab-w1`, so check that the prompt says `lab-w1`. On `lab-cp`, the kubelet works, and you would see `active (running)`.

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

Still on `lab-w1`, open the file, and change `ca-cert.crt` to `ca.crt` in `clientCAFile`:

```bash
sudo vim /var/lib/kubelet/config.yaml
```

```yaml
authentication:
  x509:
    clientCAFile: /etc/kubernetes/pki/ca.crt
```

```bash
sudo systemctl restart kubelet
```

## 5. Confirm

On `lab-cp`:

```bash
kubectl get nodes
kubectl get pods -n shop
```

The node is `Ready` in a few seconds. On `lab-w1`, `systemctl is-enabled kubelet` must say `enabled`, or the problem comes back after a restart.

## Read more

- [Troubleshooting clusters](https://kubernetes.io/docs/tasks/debug/debug-cluster/)
- [Troubleshooting kubeadm](https://kubernetes.io/docs/setup/production-environment/tools/kubeadm/troubleshooting-kubeadm/)
