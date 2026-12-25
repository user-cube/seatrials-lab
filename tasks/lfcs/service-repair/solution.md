# Repair a service that does not start

Read the reason, correct it, and start again. Here there are three problems, one behind the other.

Run every command on `lab-cp`, as root: `sudo -i`.

## 1. Read the first error

```bash
systemctl status orders --no-pager
journalctl -u orders -n 20 --no-pager
```

`status=203/EXEC` means that systemd can not run the program. The unit wants `/usr/bin/python3.9`, and this machine has another version.

```bash
sed -i 's#/usr/bin/python3.9#/usr/bin/python3#' /etc/systemd/system/orders.service
systemctl daemon-reload
```

`daemon-reload` is necessary after each change in a unit file.

## 2. Read the second error

```bash
systemctl restart orders; sleep 1
journalctl -u orders -n 20 --no-pager
```

`No such file or directory: '/var/lib/orders/started'`: the folder of the user does not exist. Create it, with the right owner:

```bash
install -d -o orders -g orders /var/lib/orders
```

## 3. Free the port

```bash
systemctl restart orders; sleep 1
journalctl -u orders -n 5 --no-pager
ss -ltnp 'sport = :8080'
```

`Address already in use`. `ss` shows the process with the port, and `systemctl status <pid>` says which service it is from: `legacy-web`.

```bash
systemctl disable --now legacy-web
systemctl enable orders
systemctl restart orders
```

## 4. Confirm

```bash
systemctl is-enabled orders
curl http://localhost:8080
```

## Good to know

- `status=217/USER`: the user of the unit does not exist. `status=200/CHDIR`: its folder does not exist.
- `StateDirectory=orders` in the unit makes `/var/lib/orders` with the right owner at each start.
- `disable` does not stop a service, and `stop` does not disable it. `--now` does both.
- After many failures in a short time, systemd stops trying. `systemctl reset-failed orders` clears the counter.

## Read more

- `man systemctl`, `man journalctl`, `man ss`
- [systemd.exec(5): Process Exit Codes](https://manpages.ubuntu.com/manpages/noble/man5/systemd.exec.5.html)
