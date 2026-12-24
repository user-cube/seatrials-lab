# Close what a node does not need

Each program on a node is one more way to get in. Remove the ones that the node does not use, and give the users only the rights they need.

Run every command on `lab-w1`.

## 1. Find the two programs

```bash
sudo ss -ltnp
```

The last column has the name and the `pid` of each program: `vsftpd` on port `21`, and `python3` on port `8088`.

Then find the service and the package of each one:

```bash
systemctl status $(sudo ss -Hltnp 'sport = :8088' | grep -oP 'pid=\K[0-9]+' | head -1) --no-pager
dpkg -S $(which vsftpd)
```

`python3` belongs to the service `share.service`. `vsftpd` comes from a package with the same name.

## 2. Remove them

```bash
sudo systemctl disable --now share.service
sudo apt-get purge -y vsftpd
```

`--now` stops the service, and `disable` keeps it stopped after a restart. If you only stop the process, `Restart=always` starts it again.

## 3. Take the rights from guest

```bash
sudo -l -U guest
sudo grep -r guest /etc/sudoers /etc/sudoers.d
```

The file `/etc/sudoers.d/80-support` gives everything to `guest`. It has nothing else, so delete it:

```bash
sudo rm /etc/sudoers.d/80-support
```

## 4. Confirm

```bash
sudo ss -ltnp
sudo -l -U guest
```

The ports `21` and `8088` are not in the list, and `guest` is `not allowed to run sudo`.

## Good to know

- In `ss`, `-l` is for the ports that listen, `-t` for TCP, `-n` for numbers and `-p` for the program. For UDP, use `-u`.
- `127.0.0.1` means that only the node can connect. `0.0.0.0` and `*` mean everybody.
- `python3` stays, because the system needs it. The service was the problem.
- A user can also get rights from a group. `id guest` shows them. The groups `sudo` and `docker` are as strong as `root`.
- A worker needs the port `10250` of the kubelet, and `30000-32767` for the NodePorts.

## Read more

- [Ports and Protocols](https://kubernetes.io/docs/reference/networking/ports-and-protocols/)
- [Security Checklist](https://kubernetes.io/docs/concepts/security/security-checklist/)
