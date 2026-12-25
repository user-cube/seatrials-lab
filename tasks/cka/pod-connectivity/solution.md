# Repair the network between the Pods of two nodes

`lab-w1` no longer forwards packets. A node is a router for its Pods: a packet comes in on the network card and must go out to the Pod. A file in `/etc/sysctl.d` turned this off.

## 1. See what works and what does not

On `lab-cp`:

```bash
kubectl get pods -n shop -o wide
kubectl exec -n shop deploy/client -- wget -qO- -T 3 api
```

It gets no answer. Try the address of the Pod of `api`, from the first command:

```bash
kubectl exec -n shop deploy/client -- wget -qO- -T 3 http://<address of the Pod>
```

This does not work either, so the Service and the DNS are not the problem. It is the network between the Pods.

The Pods are `Ready`, because the kubelet checks each one from its own node, without a second one in the way.

## 2. Look at the network plugin

```bash
kubectl get pods -n kube-system -l k8s-app=calico-node -o wide
```

Calico runs on both nodes. The problem is in the nodes themselves.

## 3. Compare the nodes

Kubernetes needs this setting on every node. Run it on `lab-cp` and on `lab-w1`:

```bash
sysctl net.ipv4.ip_forward
```

It is `1` on `lab-cp` and `0` on `lab-w1`. Find who sets it, on `lab-w1`:

```bash
grep -r ip_forward /etc/sysctl.conf /etc/sysctl.d
```

`k8s.conf` says `1` and `security-baseline.conf` says `0`. Linux reads the files in the order of their names, and the last one wins.

## 4. Correct it

On `lab-w1`, open the file and change the line to `net.ipv4.ip_forward = 1`:

```bash
sudo vim /etc/sysctl.d/security-baseline.conf
```

Then load every file again:

```bash
sudo sysctl --system
```

`sudo sysctl -w net.ipv4.ip_forward=1` alone also repairs it, but only until something loads the files again.

Calico turns the setting on when it starts. So a restart of the node or of Calico hides the problem, and it comes back in the same way.

## 5. Confirm

On `lab-w1`:

```bash
sysctl net.ipv4.ip_forward
```

On `lab-cp`:

```bash
kubectl exec -n shop deploy/client -- wget -qO- -T 3 api
```

## Read more

- [Container runtimes: enable IPv4 packet forwarding](https://kubernetes.io/docs/setup/production-environment/container-runtimes/#prerequisite-ipv4-forwarding-optional)
- [Cluster networking](https://kubernetes.io/docs/concepts/cluster-administration/networking/)
