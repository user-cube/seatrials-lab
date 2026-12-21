# Repair a control plane that does not work

There are two problems on `cka-cp`: the API server uses a wrong port for etcd, and the scheduler uses a wrong path for its kubeconfig.

The control plane components are static Pods. The kubelet runs them from the files in `/etc/kubernetes/manifests`, so they do not need the API server to start.

## 1. Look at the containers

`kubectl` does not work, so use `crictl` on `cka-cp`:

```bash
sudo crictl ps -a
```

`kube-apiserver` and `kube-scheduler` have the state `Exited`, and `etcd` is `Running`.

## 2. Repair the API server

Read its last log, with the container id from the list:

```bash
sudo crictl logs <container-id>
```

The log is also in `/var/log/containers`. The API server can not connect to `127.0.0.1:2389`. Look for the port that etcd uses:

```bash
sudo grep listen-client-urls /etc/kubernetes/manifests/etcd.yaml
```

etcd listens on port `2379`. Correct the option in `/etc/kubernetes/manifests/kube-apiserver.yaml`:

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

The scheduler can not find `/etc/kubernetes/scheduler.yaml`. The file is called `scheduler.conf`. Correct the option `--kubeconfig` in `/etc/kubernetes/manifests/kube-scheduler.yaml`:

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
