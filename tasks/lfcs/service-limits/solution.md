# Find what limits a service

A service has its own limits, in its unit. The log says which one it hit.

Run every command on `lab-cp`, as root: `sudo -i`.

## 1. See the reasons

```bash
systemctl status importer --no-pager
journalctl -u importer -u gateway -n 20 --no-pager
```

- `importer`: `Failed with result 'oom-kill'`. It needs more memory than its limit
- `gateway`: `Too many open files`

```bash
systemctl show importer -p MemoryMax
systemctl show gateway -p LimitNOFILE
pidstat -u 3 1
```

`pidstat -u` shows `report` with about 100% of a CPU.

## 2. Change the limits

```bash
systemctl set-property importer MemoryMax=300M
systemctl set-property report CPUQuota=20%
mkdir -p /etc/systemd/system/gateway.service.d
cat > /etc/systemd/system/gateway.service.d/files.conf <<'EOF'
[Service]
LimitNOFILE=4096
EOF
systemctl daemon-reload
systemctl restart gateway importer
```

- `set-property` works for the limits of the control groups: memory, CPU, disk. It writes the file by itself
- `LimitNOFILE` is a limit of the process, so it needs a file and a restart. `systemctl edit gateway` opens an editor to write it

## 3. Confirm

```bash
sleep 5
systemctl is-active importer gateway report
grep 'open files' "/proc/$(systemctl show gateway -p MainPID --value)/limits"
systemd-cgtop -n 2 -b --depth=2 | tail -20
```

## Good to know

- `uptime` shows the load: more than the number of CPUs means that processes wait. `vmstat 1` says for what: `r` is CPU, `b` is disk.
- `renice 10 <pid>` only makes a process wait for the others. `CPUQuota` is a real limit, also when the CPU is free.
- `/etc/security/limits.conf` is for the users who log in. It does nothing for the services.
- `prlimit --pid <pid>` shows and changes the limits of a process that runs.

## Read more

- `man systemd.resource-control`, `man pidstat`, `man vmstat`
- [systemd.resource-control(5)](https://manpages.ubuntu.com/manpages/noble/man5/systemd.resource-control.5.html)
