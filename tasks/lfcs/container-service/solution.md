# Run a container as a service

Podman has no daemon, so nothing starts the containers after a restart of the machine. systemd can do it: a file in `/etc/containers/systemd` describes the container, and Podman makes the service from it. This is called Quadlet.

Run every command on `lab-cp`, as root: `sudo -i`.

## 1. Build the image

```bash
podman build -t localhost/shop:1.0 /opt/shop
```

## 2. Describe the container

```bash
mkdir -p /etc/containers/systemd
cat > /etc/containers/systemd/shop.container <<'EOF'
[Unit]
Description=The shop

[Container]
ContainerName=shop
Image=localhost/shop:1.0
PublishPort=8080:80
Volume=/srv/prices:/usr/share/nginx/html/prices:ro
PodmanArgs=--memory=128m

[Service]
Restart=always

[Install]
WantedBy=multi-user.target
EOF
```

`:ro` at the end of the volume means that the container can only read it.

## 3. Start it

```bash
systemctl daemon-reload
systemctl start shop
timeout 20 bash -c 'until curl -s http://localhost:8080; do sleep 1; done'
```

`daemon-reload` makes `shop.service` from the file. Do not enable it: the section `[Install]` already does this.

## 4. Confirm

```bash
systemctl status shop --no-pager
podman ps
curl http://localhost:8080/prices/today.txt
podman stats --no-stream shop
```

## Good to know

- Another way: `podman run -d --restart=always …`, and `systemctl enable podman-restart`, which starts these containers with the machine.
- With Docker, the daemon does it: `docker run -d --restart=unless-stopped …`.
- When the service does not exist, `/usr/lib/systemd/system-generators/podman-system-generator --dryrun` shows the mistake in the file.
- On a machine with SELinux, add `:Z` to the volume, such as `:ro,Z`. Without it, the container can not read the folder.

## Read more

- `man podman-systemd.unit`, `man podman-run`
- [podman-systemd.unit(5)](https://manpages.ubuntu.com/manpages/noble/man5/podman-systemd.unit.5.html)
