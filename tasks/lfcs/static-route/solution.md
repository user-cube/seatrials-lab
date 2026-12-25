# Configure an address, a route and a name

`ip` changes the network now, and a file of Netplan changes it at each start. So write the file, and let Netplan do both.

## 1. Let the traffic pass

On `lab-w1`, as root:

```bash
echo 'net.ipv4.ip_forward = 1' > /etc/sysctl.d/70-router.conf
sysctl --system
```

## 2. Write the network of lab-cp

On `lab-cp`, as root:

```bash
ip -brief address
netplan get
```

One card has the address `10.110.0.11`. The route goes there, because `lab-w1` is in the same network. Its name depends on the machine, so the next command finds it:

```bash
card=$(ip -o -4 address show to 10.110.0.11 | awk '{ print $2 }')
cat > /etc/netplan/95-shop.yaml <<EOF
network:
  version: 2
  ethernets:
    lan0:
      addresses:
        - 10.20.0.10/24
        - fd00:20::10/64
    $card:
      routes:
        - to: 10.30.0.0/24
          via: 10.110.0.12
EOF
chmod 600 /etc/netplan/95-shop.yaml
netplan apply
```

- Netplan joins all the files of `/etc/netplan`, so this one only adds to the others
- Over SSH, `netplan try` is safer: it goes back after 2 minutes, unless you confirm

## 3. Add the name

```bash
echo '10.30.0.5 files.shop.internal' >> /etc/hosts
```

## 4. Confirm

```bash
timeout 20 bash -c 'until ping -c 1 -W 1 files.shop.internal; do sleep 1; done'
ip route get 10.30.0.5
```

`ip route get` shows the way to an address.

## Good to know

- The answer needs a way back too. Here, the server has `lab-w1` as its default route.
- `getent hosts <name>` asks in the order of `/etc/nsswitch.conf`: first `/etc/hosts`, and then DNS. `dig` asks only DNS.
- `resolvectl status` shows the DNS servers of each card. In Netplan, they are in `nameservers`.
- With NetworkManager, the tool is `nmcli`: `nmcli connection modify <name> +ipv4.routes "10.30.0.0/24 10.110.0.12"`.

## Read more

- `man netplan`, `man ip-route`, `man resolvectl`
- [Netplan: YAML configuration](https://netplan.readthedocs.io/en/stable/netplan-yaml/)
