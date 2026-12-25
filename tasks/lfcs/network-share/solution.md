# Share folders on the network

The server says who can use a folder in `/etc/exports`. autofs mounts it when somebody enters, so a server that is off does not stop the start of the machine.

## 1. Share the folders

On `lab-w1`, as root:

```bash
cat >> /etc/exports <<'EOF'
/srv/docs 10.110.0.11(ro,sync,no_subtree_check)
/srv/upload 10.110.0.11(rw,sync,no_subtree_check)
EOF
exportfs -ra
exportfs -v
```

- There is no space between the address and `(`. With a space, everybody gets these options
- `root_squash` is the default: root of the other machine becomes `nobody`

## 2. Mount them on demand

On `lab-cp`, as root:

```bash
echo '/shared /etc/auto.shared --timeout=60' > /etc/auto.master.d/shared.autofs
cat > /etc/auto.shared <<'EOF'
docs    -fstype=nfs4,ro lab-w1:/srv/docs
upload  -fstype=nfs4,rw lab-w1:/srv/upload
EOF
systemctl restart autofs
systemctl enable autofs
```

The first file says which folder autofs controls. The second one, the map, has a line for each name inside it.

## 3. Confirm

```bash
cat /shared/docs/prices.txt
su nobody -s /bin/bash -c 'touch /shared/upload/test && rm /shared/upload/test'
findmnt -t nfs4
```

`ls /shared` is empty before somebody enters. This is normal: use the whole name.

## Good to know

- `showmount -e lab-w1` shows what a server shares, with NFS version 3.
- Without autofs, a line in `/etc/fstab` with `x-systemd.automount,_netdev` also waits for the first use.
- NFS compares the numbers of the users (UID), and not their names. They must be the same in both machines.
- A network block device (NBD) shares a whole disk, and not files: `nbd-server` on one side, and `nbd-client` on the other. Only one machine can write in it.

## Read more

- `man exports`, `man auto.master`, `man 5 autofs`
- [exports(5)](https://manpages.ubuntu.com/manpages/noble/man5/exports.5.html)
