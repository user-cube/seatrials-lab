# Create a cluster with two control plane nodes

Two options of `kubeadm init` make the difference: `--control-plane-endpoint`, the common address of all the API servers, and `--upload-certs`, which shares the certificates with the next control plane nodes. You can not add the common address later without extra work, so set it now.

## 1. Create the first node

On `lab-cp`, as your own user:

```bash
sudo kubeadm init --control-plane-endpoint=k8s-api.lab:6443 --upload-certs --apiserver-advertise-address=10.110.0.11 --pod-network-cidr=10.244.0.0/16
```

The output has two join commands. Keep the first one, which ends with `--control-plane --certificate-key`: it is for control plane nodes. The other one is for workers.

Set up `kubectl`:

```bash
mkdir -p $HOME/.kube
sudo cp /etc/kubernetes/admin.conf $HOME/.kube/config
sudo chown $(id -u):$(id -g) $HOME/.kube/config
```

## 2. Install a network plugin

This example uses Calico. On `lab-cp`:

```bash
kubectl apply -f https://raw.githubusercontent.com/projectcalico/calico/v3.33.1/manifests/calico.yaml
```

## 3. Join the second node

On `lab-w1`, run the first join command with `sudo`, and add the address of this node at the end. Your token, hash and key are other ones:

```bash
sudo kubeadm join k8s-api.lab:6443 --token <token> --discovery-token-ca-cert-hash sha256:<hash> --control-plane --certificate-key <key> --apiserver-advertise-address=10.110.0.12
```

If you lost the command, these two on `lab-cp` print a new token and a new key:

```bash
kubeadm token create --print-join-command
sudo kubeadm init phase upload-certs --upload-certs
```

The key works for 2 hours.

## 4. Confirm

On `lab-cp`:

```bash
kubectl get nodes
kubectl get pods -n kube-system -l component=etcd -o wide
```

Both nodes have the role `control-plane`, and there is one etcd on each.

## In a real cluster

- `k8s-api.lab` is the address of a load balancer in front of the API servers. Here it is only `lab-cp`, so the loss of `lab-cp` still stops everything.
- Use 3 control plane nodes. etcd needs a majority of its members: with 2, it can not lose any.

## Read more

- [Creating highly available clusters with kubeadm](https://kubernetes.io/docs/setup/production-environment/tools/kubeadm/high-availability/)
- [Options for highly available topology](https://kubernetes.io/docs/setup/production-environment/tools/kubeadm/ha-topology/)
