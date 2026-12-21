# Upgrade a cluster with kubeadm

The order matters: first the control plane, then the workers. Upgrade one minor version at a time.

## 1. Upgrade kubeadm on both nodes

Run this step on `cka-cp` **and** on `cka-w1`. The file of the package repository has the minor version in its address, so change it first:

```bash
sudo sed -i 's#/v1.37/#/v1.38/#' /etc/apt/sources.list.d/kubernetes.list
sudo apt-get update
sudo apt-mark unhold kubeadm
sudo apt-get install -y kubeadm
sudo apt-mark hold kubeadm
kubeadm version -o short
```

## 2. Upgrade the control plane

On `cka-cp`, look at the plan, and apply the version of `kubeadm`:

```bash
sudo kubeadm upgrade plan
sudo kubeadm upgrade apply $(kubeadm version -o short)
```

This upgrades the control plane components, CoreDNS and kube-proxy. `kubectl get nodes` still shows 1.37, because it shows the version of the kubelet.

## 3. Upgrade the kubelet of cka-cp

```bash
kubectl drain cka-cp --ignore-daemonsets --delete-emptydir-data
sudo apt-mark unhold kubelet kubectl
sudo apt-get install -y kubelet kubectl
sudo apt-mark hold kubelet kubectl
sudo systemctl daemon-reload
sudo systemctl restart kubelet
kubectl uncordon cka-cp
```

The new kubelet restarts the control plane Pods, so `kubectl` can fail for up to 1 minute. Try again until it answers.

## 4. Upgrade cka-w1

On `cka-w1`, upgrade the configuration of the kubelet. Workers use `upgrade node`, not `upgrade apply`:

```bash
sudo kubeadm upgrade node
```

On `cka-cp`, drain the worker:

```bash
kubectl drain cka-w1 --ignore-daemonsets --delete-emptydir-data
```

On `cka-w1`, upgrade the kubelet with the same commands as in step 3, without `drain` and `uncordon`. Then, on `cka-cp`:

```bash
kubectl uncordon cka-w1
```

In this lab the Pods of `web` stay `Pending` while `cka-w1` is drained, because there is no other worker.

## 5. Confirm

```bash
kubectl get nodes
kubectl get pods -A
```

A common mistake is to forget `uncordon`. The node then shows `Ready,SchedulingDisabled`.

## Read more

- [Upgrading kubeadm clusters](https://kubernetes.io/docs/tasks/administer-cluster/kubeadm/kubeadm-upgrade/)
- [Upgrading Linux nodes](https://kubernetes.io/docs/tasks/administer-cluster/kubeadm/upgrading-linux-nodes/)
- [Changing the Kubernetes package repository](https://kubernetes.io/docs/tasks/administer-cluster/kubeadm/change-package-repository/)
