# Repair the traffic between the nodes

Calico puts the packets between two nodes inside others, in a tunnel. It is IP inside IP, the protocol number `4`. So follow a packet, and see where it stops.

## 1. See what works

On `lab-cp`:

```bash
kubectl get pods -n shop -o wide
kubectl exec -n shop client -- wget -qO- -T 3 http://web
ip route | grep tunl0
```

The Pods run, and the route to the Pods of `lab-w1` is there. It uses the interface `tunl0`, which is the tunnel.

## 2. Follow the packet

On `lab-w1`, send a request, and listen on both sides of the tunnel:

```bash
sudo timeout 6 tcpdump -i eth0 -nn 'ip proto 4' &
sudo timeout 6 tcpdump -i tunl0 -nn &
sudo crictl exec $(sudo crictl ps -q --name client) wget -qO- -T 3 http://web
wait
```

On `eth0`, there are packets in both directions between `10.110.0.12` and `10.110.0.11`. On `tunl0`, only packets that go out. So the answers arrive at `lab-w1`, but they do not leave the tunnel. Something on this node drops them.

## 3. Look at the firewall

On `lab-w1`:

```bash
sudo nft list table inet guard
systemctl cat guard
```

The rule `meta l4proto 4 drop`, or `meta l4proto ipencap drop`, refuses the protocol of the tunnel. The rules come from the file `/etc/guard.nft`, which the service `guard` loads.

## 4. Correct the file

On `lab-w1`:

```bash
sudo vi /etc/guard.nft
```

Delete the line with `l4proto 4`, and keep the one of the port `23`. The same without an editor:

```bash
sudo sed -i '/l4proto 4 /d' /etc/guard.nft
```

Then load it:

```bash
sudo systemctl restart guard
```

## 5. Confirm

On `lab-cp`:

```bash
kubectl exec -n shop client -- wget -qO- http://web | grep title
```

It shows `Welcome to nginx!`.

## Good to know

- If you only delete the rule with `nft delete rule`, it comes back after a restart. Correct the file too.
- Each network has its own needs. IP inside IP is the protocol `4`, VXLAN is the UDP port `4789`, or `8472` in Cilium, and WireGuard is the UDP port `51820` or `51871`. BGP uses the TCP port `179`.
- When small packets pass and large ones do not, look at the MTU. A tunnel needs some bytes of each packet.
- Pods on the same node do not use the tunnel. So if only those work, look at what is between the nodes.

## Read more

- [Cluster Networking](https://kubernetes.io/docs/concepts/cluster-administration/networking/)
- [Debug Services](https://kubernetes.io/docs/tasks/debug/debug-application/debug-service/)
