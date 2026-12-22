# Repair a control plane that does not work

There are two problems on `cka-cp`: the API server uses a wrong port for etcd, and the scheduler uses a wrong path for its kubeconfig.

The control plane components are static Pods. The kubelet runs them from the files in `/etc/kubernetes/manifests`, so they do not need the API server to start.

Run every command on `cka-cp`, as your own user. `kubectl` is not set up for root: after `sudo -i`, it says `The connection to the server localhost:8080 was refused`. Leave the root shell with `exit`.

## 1. Look at the containers

`kubectl` does not work, so use `crictl`:

```bash
sudo crictl ps -a
```

`kube-apiserver` and `kube-scheduler` have the state `Exited`, and `etcd` is `Running`.

## 2. Repair the API server

Read the log of its last container:

```bash
sudo crictl logs $(sudo crictl ps -a -q --name kube-apiserver | head -1)
```

The log is also in `/var/log/containers`. The API server can not connect to `127.0.0.1:2389`. Compare the port that etcd uses with the one that the API server asks for:

```bash
sudo grep listen-client-urls /etc/kubernetes/manifests/etcd.yaml
sudo grep etcd-servers /etc/kubernetes/manifests/kube-apiserver.yaml
```

etcd listens on port `2379`, but the API server has `2389`. This is the fault. Open the file of the API server:

```bash
sudo vim /etc/kubernetes/manifests/kube-apiserver.yaml
```

Change `2389` to `2379` in this line, and leave the rest as it is:

```yaml
- --etcd-servers=https://127.0.0.1:2379
```

The kubelet sees the change and starts the Pod again. Wait until `kubectl` answers, which can take 1 minute:

```bash
kubectl get nodes
```

## 3. Find out why the Pods do not start

```bash
kubectl get pods -n shop
kubectl get pods -n kube-system
```

The Pods are `Pending` and have no events, which means that no scheduler looked at them. `kube-scheduler-cka-cp` is not ready. Read its log:

```bash
kubectl logs -n kube-system kube-scheduler-cka-cp
```

The scheduler can not find `/etc/kubernetes/scheduler.yaml`. The file is called `scheduler.conf`. Open the file of the scheduler:

```bash
sudo vim /etc/kubernetes/manifests/kube-scheduler.yaml
```

Change `scheduler.yaml` to `scheduler.conf` in this line:

```yaml
- --kubeconfig=/etc/kubernetes/scheduler.conf
```

## 4. Confirm

```bash
kubectl get pods -n kube-system
kubectl get pods -n shop
```

## Read more

- [Troubleshooting clusters](https://kubernetes.io/docs/tasks/debug/debug-cluster/)
- [Debugging Kubernetes nodes with crictl](https://kubernetes.io/docs/tasks/debug/debug-cluster/crictl/)
- [Static Pods](https://kubernetes.io/docs/tasks/configure-pod-container/static-pod/)
