# Announce a Service to a router with BGP

Routers tell each other which addresses they can reach with BGP. When a node of the cluster does the same, the router knows where to send the packets of a Service.

Run every command on `lab-cp`.

## 1. See how it is now

```bash
kubectl get services -n shop --show-labels
sudo vtysh -c 'show bgp summary'
```

The router waits for `10.110.0.12`, and its state is `Idle`, `Active` or `Connect`. All three mean that there is no session yet.

## 2. Create the three objects

```bash
kubectl apply -f - <<'EOF'
apiVersion: cilium.io/v2
kind: CiliumBGPAdvertisement
metadata:
  name: public
  labels:
    advertise: public
spec:
  advertisements:
    - advertisementType: Service
      service:
        addresses: [LoadBalancerIP]
      selector:
        matchLabels:
          announce: "yes"
---
apiVersion: cilium.io/v2
kind: CiliumBGPPeerConfig
metadata:
  name: router
spec:
  families:
    - afi: ipv4
      safi: unicast
      advertisements:
        matchLabels:
          advertise: public
---
apiVersion: cilium.io/v2
kind: CiliumBGPClusterConfig
metadata:
  name: lab
spec:
  nodeSelector:
    matchLabels:
      kubernetes.io/hostname: lab-w1
  bgpInstances:
    - name: lab
      localASN: 65010
      peers:
        - name: router
          peerASN: 65000
          peerAddress: 10.110.0.11
          peerConfigRef:
            name: router
EOF
```

- CiliumBGPClusterConfig says which nodes talk, and with whom. `localASN` is the number of the cluster, and `peerASN` is the one of the router
- CiliumBGPPeerConfig has the settings of a peer. It chooses the announcements by their label, here `advertise: public`
- CiliumBGPAdvertisement says what to announce. Its `selector` chooses the Services

## 3. Confirm

It takes some seconds.

```bash
sleep 15
cilium bgp peers
sudo vtysh -c 'show bgp summary'
sudo vtysh -c 'show ip bgp'
```

The session is `established`. The router has one route, to the address of `web`, with `10.110.0.12` as the next hop.

## Good to know

- Without `advertisements` in the CiliumBGPPeerConfig, or with a wrong label, the session starts and announces nothing. `cilium bgp routes advertised ipv4 unicast` shows what each node announces.
- `advertisementType: PodCIDR` announces the addresses of the Pods. With it, the network can reach them without a tunnel.
- With many nodes, each one announces the same address, and the router divides the traffic between them.
- If the router is in the same network, `l2announcements` of Cilium does it with ARP, without BGP.
- Private networks use the ASNs from `64512` to `65534`.

## Read more

- [Cilium: BGP Control Plane](https://docs.cilium.io/en/stable/network/bgp-control-plane/bgp-control-plane/)
- [Cilium: LoadBalancer IP Address Management](https://docs.cilium.io/en/stable/network/lb-ipam/)
