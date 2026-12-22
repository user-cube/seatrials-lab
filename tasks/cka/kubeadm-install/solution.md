# Install a cluster with kubeadm

## 1. Prepare both nodes

Run this step on `cka-cp` **and** on `cka-w1`, as root (`sudo -i`).

Load the kernel modules and let the node forward traffic:

```bash
printf 'overlay\nbr_netfilter\n' > /etc/modules-load.d/k8s.conf
modprobe overlay
modprobe br_netfilter

cat > /etc/sysctl.d/k8s.conf <<EOF
net.ipv4.ip_forward = 1
net.bridge.bridge-nf-call-iptables = 1
net.bridge.bridge-nf-call-ip6tables = 1
EOF
sysctl --system
```

Install containerd and set the systemd cgroup driver, which is the default of the kubelet:

```bash
apt-get update
apt-get install -y apt-transport-https ca-certificates curl gpg containerd
mkdir -p /etc/containerd
containerd config default | sed 's/SystemdCgroup = false/SystemdCgroup = true/' > /etc/containerd/config.toml
systemctl restart containerd
```

Add the Kubernetes package repository. Ubuntu does not have these packages, so without this step `apt-get` says `Unable to locate package kubelet`:

```bash
mkdir -p -m 755 /etc/apt/keyrings
curl -fsSL https://pkgs.k8s.io/core:/stable:/v1.37/deb/Release.key | gpg --dearmor -o /etc/apt/keyrings/kubernetes-apt-keyring.gpg
echo 'deb [signed-by=/etc/apt/keyrings/kubernetes-apt-keyring.gpg] https://pkgs.k8s.io/core:/stable:/v1.37/deb/ /' > /etc/apt/sources.list.d/kubernetes.list
```

Each minor version has its own repository. In the exam, copy these commands from [Installing kubeadm](https://kubernetes.io/docs/setup/production-environment/tools/kubeadm/install-kubeadm/), and check the version in both addresses.

Then install the packages:

```bash
apt-get update
apt-get install -y kubelet kubeadm kubectl
apt-mark hold kubelet kubeadm kubectl
```

The package `cri-tools` is optional. It has `crictl`, which shows the containers of a node when `kubectl` does not work.

Do all of this step on `cka-w1` too, before you go on.

## 2. Create the control plane

On `cka-cp`, as your own user (`exit` leaves the root shell):

```bash
sudo kubeadm init --apiserver-advertise-address=10.110.0.11 --pod-network-cidr=10.244.0.0/16
```

Then set up `kubectl` for your user, as the output of `kubeadm init` says:

```bash
mkdir -p $HOME/.kube
sudo cp /etc/kubernetes/admin.conf $HOME/.kube/config
sudo chown $(id -u):$(id -g) $HOME/.kube/config
```

## 3. Install a network plugin

The nodes stay `NotReady` until there is one. This example uses Calico. On `cka-cp`:

```bash
kubectl apply -f https://raw.githubusercontent.com/projectcalico/calico/v3.33.1/manifests/calico.yaml
```

## 4. Join the worker

On `cka-cp`, print the join command:

```bash
kubeadm token create --print-join-command
```

Run the command that it prints on `cka-w1`, with `sudo`. If it says `kubeadm: command not found`, step 1 is missing on `cka-w1`.

## 5. Confirm

On `cka-cp`:

```bash
kubectl get nodes -o wide
kubectl get pods -A
```

Both nodes must be `Ready`, and every Pod must be `Running`. This takes about one minute.

## Read more

- [Creating a cluster with kubeadm](https://kubernetes.io/docs/setup/production-environment/tools/kubeadm/create-cluster-kubeadm/)
- [Container runtimes](https://kubernetes.io/docs/setup/production-environment/container-runtimes/)
