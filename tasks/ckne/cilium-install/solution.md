# Install Cilium in a cluster without a network

Kubernetes does not have a network of its own. A CNI plugin gives each Pod an address, and carries the packets between the nodes. Without one, the kubelet says that the node is not ready.

Run every command on `lab-cp`.

## 1. See the problem

```bash
kubectl get nodes
kubectl describe node lab-w1 | grep NetworkPluginNotReady
kubectl get nodes -o custom-columns=NAME:.metadata.name,CIDR:.spec.podCIDR
```

Each node already has a range for its Pods, in `podCIDR`.

## 2. Install Cilium

```bash
cilium install --version 1.20.6 --set ipam.mode=kubernetes
```

- `ipam.mode=kubernetes` takes the addresses from the `podCIDR` of each node
- Without it, Cilium uses its own range, `10.0.0.0/8`. The nodes of this lab have addresses in that range too, so the two would be mixed

## 3. Wait

```bash
cilium status --wait
```

It takes about a minute.

## 4. Confirm

```bash
kubectl get nodes
kubectl get pods -n shop -o wide
pod=$(kubectl get pods -n shop --field-selector spec.nodeName=lab-w1 -o name)
kubectl exec -n shop $pod -- wget -qO- http://web | grep title
```

The nodes are `Ready`. The Pod of `lab-cp` has an address of `10.244.0.0/24`, and the one of `lab-w1` has one of `10.244.1.0/24`.

## Good to know

- With Helm, it is `helm install cilium oci://quay.io/cilium/charts/cilium --version 1.20.6 -n kube-system --set ipam.mode=kubernetes`. The program `cilium` uses the same chart.
- The kubelet reads the plugin from `/etc/cni/net.d`, and the programs are in `/opt/cni/bin`. If there are many files, it uses the first one by name.
- Do not change `ipam.mode` in a cluster with Pods. They would keep the old addresses.
- `cilium connectivity test` tries many kinds of traffic, but it takes some minutes.

## Read more

- [Network Plugins](https://kubernetes.io/docs/concepts/extend-kubernetes/compute-storage-net/network-plugins/)
- [Cilium: IP Address Management](https://docs.cilium.io/en/stable/network/concepts/ipam/)
