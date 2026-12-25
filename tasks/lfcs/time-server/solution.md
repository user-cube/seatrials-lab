# Keep the clock right

A server says who can ask with `allow`. A client says who it asks with `server`.

## 1. Prepare the server

On `lab-w1`, as root:

```bash
cat > /etc/chrony/conf.d/server.conf <<'EOF'
allow 10.110.0.0/24
local stratum 10
EOF
systemctl restart chrony
```

- Without `allow`, chrony is only a client, and answers to nobody
- `local stratum 10` lets it answer when it can not reach its own servers. The high number says that it is not a very good clock

## 2. Use it in the other machine

On `lab-cp`, as root. First, turn off the servers that the package brings:

```bash
sed -i -E 's/^(pool|server) /# &/' /etc/chrony/chrony.conf
echo 'server lab-w1 iburst' > /etc/chrony/sources.d/lab.sources
systemctl restart chrony
```

`iburst` sends some questions at the start, so the clock is right after a few seconds.

## 3. Set the time zone

```bash
timedatectl set-timezone Europe/Lisbon
```

## 4. Confirm

```bash
for _ in $(seq 15); do grep -q '\^\* lab-w1' <<< "$(chronyc sources)" && break; sleep 2; done
chronyc sources
timedatectl
```

The `*` before `lab-w1` means that this is the source in use.

## Good to know

- `chronyc tracking` shows the difference between the clock and the source.
- `chronyc makestep` corrects a big difference at once.
- NTP uses the port 123, UDP. A firewall on the server must let it in.
- Without chrony, Ubuntu uses `systemd-timesyncd`: its server is in `/etc/systemd/timesyncd.conf`. It is only a client.

## Read more

- `man chrony.conf`, `man chronyc`, `man timedatectl`
- [chrony.conf(5)](https://manpages.ubuntu.com/manpages/noble/man5/chrony.conf.5.html)
