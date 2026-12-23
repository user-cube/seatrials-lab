# Upgrade a cluster with kubeadm

The order matters: first the control plane, then the workers. Upgrade one minor version at a time.

Each block of commands says on which node to run it.

## 1. Upgrade kubeadm on both nodes

The file of the package repository has the minor version in its address, so change it first. On `lab-cp`, and then again on `lab-w1`:

```bash
sudo sed -i 's#/v1.37/#/v1.38/#' /etc/apt/sources.list.d/kubernetes.list
sudo apt-get update
sudo apt-mark unhold kubeadm
sudo apt-get install -y kubeadm
sudo apt-mark hold kubeadm
kubeadm version -o short
```

## 2. Upgrade the control plane

On `lab-cp`, look at the plan, and apply the version of `kubeadm`:

```bash
sudo kubeadm upgrade plan
sudo kubeadm upgrade apply $(kubeadm version -o short)
```

This upgrades the control plane components, CoreDNS and kube-proxy. `kubectl get nodes` still shows 1.37, because it shows the version of the kubelet.

## 3. Upgrade the kubelet of lab-cp

On `lab-cp`, drain the node, and upgrade the packages:

```bash
kubectl drain lab-cp --ignore-daemonsets --delete-emptydir-data
sudo apt-mark unhold kubelet kubectl
sudo apt-get install -y kubelet kubectl
sudo apt-mark hold kubelet kubectl
sudo systemctl daemon-reload
sudo systemctl restart kubelet
```

The new kubelet restarts the control plane Pods, so `kubectl` can fail for up to 1 minute. Try again until it answers:

```bash
kubectl uncordon lab-cp
```

Now `kubectl get nodes` shows 1.38 for `lab-cp`, and 1.37 for `lab-w1`.

## 4. Upgrade the kubelet of lab-w1

On `lab-w1`, upgrade the configuration of the kubelet. Workers use `upgrade node`, not `upgrade apply`. This does not upgrade the kubelet itself:

```bash
sudo kubeadm upgrade node
```

On `lab-cp`, drain the worker:

```bash
kubectl drain lab-w1 --ignore-daemonsets --delete-emptydir-data
```

On `lab-w1`, upgrade the packages, and restart the kubelet:

```bash
sudo apt-mark unhold kubelet kubectl
sudo apt-get install -y kubelet kubectl
sudo apt-mark hold kubelet kubectl
sudo systemctl daemon-reload
sudo systemctl restart kubelet
```

On `lab-cp`, let the worker accept Pods again:

```bash
kubectl uncordon lab-w1
```

In this lab the Pods of `web` stay `Pending` while `lab-w1` is drained, because there is no other worker.

## 5. Confirm

On `lab-cp`:

```bash
kubectl get nodes
kubectl get pods -A
```

Both nodes show `Ready` and 1.38. If not:

- `Ready,SchedulingDisabled` means that `uncordon` is missing for this node.
- 1.37 means that the kubelet of this node was not upgraded, or not restarted. `kubelet --version` on the node shows the installed version.

## Read more

- [Upgrading kubeadm clusters](https://kubernetes.io/docs/tasks/administer-cluster/kubeadm/kubeadm-upgrade/)
- [Upgrading Linux nodes](https://kubernetes.io/docs/tasks/administer-cluster/kubeadm/upgrading-linux-nodes/)
- [Changing the Kubernetes package repository](https://kubernetes.io/docs/tasks/administer-cluster/kubeadm/change-package-repository/)
