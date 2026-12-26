# Filter and translate the traffic

nftables has all the rules in one file. Here, one table changes the addresses (NAT), and another one filters.

Run every command on `lab-cp`, as root: `sudo -i`.

## 1. Let the traffic pass between the networks

```bash
echo 'net.ipv4.ip_forward = 1' > /etc/sysctl.d/70-router.conf
sysctl --system
```

## 2. Write the rules

```bash
cat > /etc/nftables.conf <<'EOF'
#!/usr/sbin/nft -f
flush ruleset

table ip nat {
  chain prerouting {
    type nat hook prerouting priority dstnat;
    tcp dport 8080 dnat to 192.168.50.10:80
  }
  chain postrouting {
    type nat hook postrouting priority srcnat;
    ip saddr 192.168.50.0/24 ip daddr != 192.168.50.0/24 masquerade
  }
}

table inet filter {
  chain input {
    type filter hook input priority filter; policy accept;
    iif "lo" accept
    tcp dport 9000 drop
  }
}
EOF
nft -c -f /etc/nftables.conf
```

- `prerouting` changes the destination, before the machine chooses the way. `postrouting` changes the source, at the end
- `masquerade` uses the address of the card where the traffic goes out
- `iif "lo" accept` comes first, so the machine itself can always use the port 9000
- `nft -c` only checks the file

## 3. Load them, now and at each start

```bash
systemctl enable nftables
systemctl restart nftables
```

## 4. Confirm

```bash
nft list ruleset
curl http://localhost:9000
```

From `lab-w1`:

```bash
curl http://lab-cp:8080
curl http://lab-cp:8000
curl -m 3 http://lab-cp:9000
```

## Good to know

- `flush ruleset` deletes every rule first. Docker and Kubernetes also write rules, so do not use it on their machines.
- With iptables: `iptables -t nat -A PREROUTING -p tcp --dport 8080 -j DNAT --to-destination 192.168.50.10:80`, and the package `iptables-persistent` keeps the rules.
- A safer filter has `policy drop`, and a list of what enters. First, accept `ct state established,related` and SSH, or you lose your session.
- `drop` gives no answer, and the client waits. `reject` says at once that the port is closed.

## Read more

- `man nft`, `man iptables`
- [nft(8)](https://manpages.ubuntu.com/manpages/noble/man8/nft.8.html)
