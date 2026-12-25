# Turn a program into a service

A unit file says what to run, who runs it, what to do when it fails, and when to start.

Run every command on `lab-cp`, as root: `sudo -i`.

## 1. Write the unit

```bash
cat > /etc/systemd/system/stock.service <<'EOF'
[Unit]
Description=Stock of the shop
Wants=network-online.target
After=network-online.target

[Service]
User=stock
EnvironmentFile=/etc/stock.conf
ExecStart=/opt/stock/stock.py
Restart=on-failure
RestartSec=2
MemoryMax=100M
ProtectSystem=strict
ReadWritePaths=/var/lib/stock

[Install]
WantedBy=multi-user.target
EOF
```

- `After` gives only the order. `Wants` makes sure that the network is also there
- `ProtectSystem=strict` makes the whole system only to read, and `ReadWritePaths` opens one folder
- `WantedBy=multi-user.target` is what `systemctl enable` uses

## 2. Check, and start it

```bash
systemd-analyze verify /etc/systemd/system/stock.service
systemctl daemon-reload
systemctl enable --now stock
```

## 3. Try a failure

```bash
sleep 1
systemctl kill --signal=KILL stock
sleep 4
curl http://localhost:8300
```

## 4. Confirm

```bash
systemctl status stock --no-pager
journalctl -u stock -n 10 --no-pager
```

## Good to know

- `systemctl edit stock` changes only some lines, in a file of its own. `systemctl cat stock` shows everything together.
- `Restart=on-failure` does not start a program that ended well. `Restart=always` does.
- `systemd-analyze security stock` lists what else you can close.
- When the program needs more memory than `MemoryMax`, the kernel kills it, and the log says `oom-kill`.

## Read more

- `man systemd.service`, `man systemd.unit`, `man systemd.exec`
- [systemd.service(5)](https://manpages.ubuntu.com/manpages/noble/man5/systemd.service.5.html)
