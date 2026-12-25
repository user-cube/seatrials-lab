# Join network cards

A bond is one card made of two, for the day when a cable fails. A bridge is a switch inside the machine, and the virtual machines use it.

Run every command on `lab-cp`, as root: `sudo -i`.

## 1. Write the file

```bash
cat > /etc/netplan/95-ports.yaml <<'EOF'
network:
  version: 2
  ethernets:
    port1: {}
    port2: {}
    port3: {}
  bonds:
    bond0:
      interfaces: [port1, port2]
      addresses: [10.40.0.10/24]
      parameters:
        mode: active-backup
        mii-monitor-interval: 100
  bridges:
    br0:
      interfaces: [port3]
      addresses: [10.50.0.1/24]
EOF
chmod 600 /etc/netplan/95-ports.yaml
netplan apply
```

- The addresses go in the bond and in the bridge, and never in their cards
- Without `mii-monitor-interval`, the bond does not see that a cable failed

## 2. Confirm

```bash
timeout 30 bash -c 'until ping -c 1 -W 1 10.40.0.1; do sleep 1; done'
cat /proc/net/bonding/bond0
ip -brief link show master br0
```

## 3. Try a failure

```bash
ip link set port1 down
grep 'Currently Active' /proc/net/bonding/bond0
ping -c 2 10.40.0.1
ip link set port1 up
```

The other card takes its place, and the address stays.

## Good to know

- `active-backup` works with any switch. `802.3ad` (LACP) uses the two cards together, but the switch must know it.
- `bridge link` shows the cards of each bridge, and `bridge fdb show` the MAC addresses that it knows.
- To do it only until the next start: `ip link add br0 type bridge`, and `ip link set port3 master br0`.

## Read more

- `man netplan`, `man ip-link`, `man bridge`
- [Netplan: YAML configuration](https://netplan.readthedocs.io/en/stable/netplan-yaml/)
