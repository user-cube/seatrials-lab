# Leave the cluster with a fixed address

When a Pod talks to the outside, its node puts its own address in the packets. With an egress gateway, one node does it for all the Pods that you choose, so the outside always sees the same address.

Run every command on `lab-cp`.

## 1. See how it is now

```bash
kubectl get pods -n bank -o wide --show-labels
kubectl exec -n bank daemonset/billing -- curl -s http://172.30.0.1:8080
```

The partner refuses, and shows the address that it saw.

## 2. Create the policy

```bash
kubectl apply -f - <<'EOF'
apiVersion: cilium.io/v2
kind: CiliumEgressGatewayPolicy
metadata:
  name: billing
spec:
  selectors:
    - podSelector:
        matchLabels:
          io.kubernetes.pod.namespace: bank
          app: billing
  destinationCIDRs:
    - 172.30.0.0/24
  egressGateway:
    nodeSelector:
      matchLabels:
        kubernetes.io/hostname: lab-w1
    egressIP: 10.110.0.50
EOF
```

- `selectors` chooses the Pods. The policy is for the whole cluster, so the label `io.kubernetes.pod.namespace` chooses the namespace
- `destinationCIDRs` is where they go. The rest of their traffic does not change
- `egressGateway` is the node that sends the packets, and `egressIP` is an address that this node must have

## 3. Confirm

```bash
sleep 5
for pod in $(kubectl get pods -n bank -o name); do echo "$pod $(kubectl exec -n bank $pod -- curl -s http://172.30.0.1:8080)"; done
kubectl exec -n kube-system daemonset/cilium -c cilium-agent -- cilium-dbg bpf egress list
```

The two Pods of `billing` get `welcome, 10.110.0.50`, also the one on `lab-cp`. The Pods of `web` do not.

## Good to know

- The feature needs `egressGateway.enabled`, `bpf.masquerade` and `kubeProxyReplacement` in Cilium.
- If the gateway node does not have the `egressIP`, or no node has the labels, Cilium drops the packets.
- With one gateway, everything stops when that node stops. Use the list `egressGateways` for more than one.
- Istio has an egress gateway too. It is a proxy that reads HTTP and TLS, so it can choose by the name of the site. The one of Cilium only sees addresses.
- A policy like this does not stop the other Pods. For that, use a NetworkPolicy with `egress`.

## Read more

- [Cilium: Egress Gateway](https://docs.cilium.io/en/stable/network/egress-gateway/egress-gateway/)
- [Istio: Egress Gateways](https://istio.io/latest/docs/tasks/traffic-management/egress/egress-gateway/)
