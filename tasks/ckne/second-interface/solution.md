# Give a Pod a second network interface

Kubernetes gives each Pod one interface. Multus calls the normal plugin for that one, and then other plugins for the ones that the Pod asks for. A NetworkAttachmentDefinition has the configuration of one of these plugins.

Run every command on `lab-cp`.

## 1. Create the network

```bash
kubectl apply -f - <<'EOF'
apiVersion: k8s.cni.cncf.io/v1
kind: NetworkAttachmentDefinition
metadata:
  name: storage
  namespace: media
spec:
  config: |
    {
      "cniVersion": "0.3.1",
      "name": "storage",
      "type": "bridge",
      "bridge": "br-storage",
      "ipam": {
        "type": "host-local",
        "subnet": "172.30.0.0/24",
        "rangeStart": "172.30.0.100",
        "rangeEnd": "172.30.0.150"
      }
    }
EOF
```

- `type` is the CNI plugin, a program in `/opt/cni/bin` of the node
- `bridge` is the name of the bridge on the node
- `ipam` says how to give the addresses. `host-local` keeps the list on the node

## 2. Ask for it in the Deployment

```bash
kubectl edit deployment player -n media
```

Add the annotation to the Pod, in `spec.template.metadata`, and not to the Deployment:

```yaml
      annotations:
        k8s.v1.cni.cncf.io/networks: storage@storage0
```

It is the name of the network, `@`, and the name of the interface. The same without an editor:

```bash
kubectl patch deployment player -n media -p '{"spec": {"template": {"metadata": {"annotations": {"k8s.v1.cni.cncf.io/networks": "storage@storage0"}}}}}'
```

## 3. Confirm

```bash
kubectl rollout status deployment player -n media
kubectl exec -n media deploy/player -- ip -4 addr
kubectl exec -n media deploy/player -- wget -qO- http://172.30.0.1:8000
```

The Pod has `eth0` with an address `10.244...`, and `storage0` with one from `172.30.0.100`. The last command shows `storage of lab-w1`.

## Good to know

- Without `@storage0`, the interface is called `net1`.
- Multus writes what it did in the annotation `k8s.v1.cni.cncf.io/network-status` of the Pod. If something fails, the reason is in `kubectl describe pod`.
- A network of another namespace is `namespace/name`.
- Services and NetworkPolicies use only `eth0`. The second interface is outside of them.
- `host-local` does not know the other nodes. If the same network is on many nodes, two Pods can get the same address, so use an IPAM for the whole cluster, such as `whereabouts`.
- Other common plugins are `macvlan`, `ipvlan` and `sriov`.

## Read more

- [Multus CNI](https://github.com/k8snetworkplumbingwg/multus-cni)
- [Network Plugins](https://kubernetes.io/docs/concepts/extend-kubernetes/compute-storage-net/network-plugins/)
