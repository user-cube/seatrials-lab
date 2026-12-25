# Find why a server does not answer

There are three causes, one behind the other: the name, the firewall and the address where nginx listens. Each repair changes the error, so read it again after each step.

Run every command as root: `sudo -i`.

## 1. The name

On `lab-cp`:

```bash
curl -m 5 http://shop.lab:8088
getent hosts shop.lab
ip route get 10.110.0.12
ping -c 2 10.110.0.12
```

`shop.lab` is `10.110.0.21`, and the server is `10.110.0.12`. The way to the server works. Find the old address, and correct it:

```bash
grep -n shop.lab /etc/hosts
sed -i 's/^10.110.0.21 shop.lab$/10.110.0.12 shop.lab/' /etc/hosts
```

## 2. The firewall

On `lab-cp`, the error is now a timeout:

```bash
nc -zv -w 3 shop.lab 8088
```

A timeout with a `ping` that works means that something drops the packets. On `lab-w1`:

```bash
nft list ruleset
```

The policy is `drop`, and only port 22 is open. Open the port in the file, and load it again:

```bash
sed -i 's/^\( *\)tcp dport 22 accept$/\1tcp dport { 22, 8088 } accept/' /etc/nftables.conf
nft -c -f /etc/nftables.conf
systemctl restart nftables
```

`nft add rule` alone would work only until the restart. `nft -c` looks for mistakes in the file, and changes nothing.

## 3. The address of the service

On `lab-cp`, `nc` now says `Connection refused`: the packet arrives, and nobody listens. On `lab-w1`:

```bash
ss -ltnp
```

nginx listens on `127.0.0.1:8088`, so only `lab-w1` can connect. Change it to every address:

```bash
grep -rn listen /etc/nginx/sites-enabled
sed -i 's/listen 127.0.0.1:8088;/listen 8088;/' /etc/nginx/sites-enabled/default
nginx -t
systemctl restart nginx
```

## 4. The port of the packets

On `lab-cp`:

```bash
timeout 10 tcpdump -ni any -c 1 'udp and dst host 10.110.0.12'
```

The number after `10.110.0.12.` is the port. Write it in the file:

```bash
echo 7341 > /opt/port.txt
```

`ss -unp` almost never shows this program, because each socket lives for only a moment.

## 5. Confirm

On `lab-cp`:

```bash
curl http://shop.lab:8088
nc -zv -w 3 shop.lab 9100
cat /opt/port.txt
```

The second command must still end with a timeout.

## Good to know

- `No route to host` is about the way, or a machine that is not there. `Connection refused` is about the service. A timeout is about a firewall.
- When you do not know which side has the problem, run `tcpdump -ni any port 8088` on both. The packet that arrives and gets no answer shows it.
- `iftop` shows who uses the network, and `ip -s link` shows the errors of the card.

## Read more

- `man tcpdump`, `man pcap-filter`, `man ss`, `man nft`
- [ss(8)](https://manpages.ubuntu.com/manpages/noble/man8/ss.8.html)
