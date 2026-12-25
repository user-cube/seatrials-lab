# Prepare a disk, and add swap

Partition, filesystem, `/etc/fstab`, mount: the order is always the same.

Run every command on `lab-cp`, as root: `sudo -i`.

## 1. Make the partitions

```bash
parted -s /dev/loop22 mklabel gpt mkpart shared ext4 1MiB 601MiB mkpart swap linux-swap 601MiB 100%
partprobe /dev/loop22
udevadm settle
lsblk /dev/loop22
```

`parted` with `-s` asks nothing. `fdisk` and `gdisk` do the same with menus: `g`, `n`, `w`.

## 2. Make the filesystem and the swap

```bash
mkfs.ext4 -q -L shared /dev/loop22p1
mkswap /dev/loop22p2
fallocate -l 256M /swapfile
chmod 600 /swapfile
mkswap /swapfile
```

## 3. Write /etc/fstab

```bash
mkdir -p /srv/shared
cat >> /etc/fstab <<EOF
UUID=$(blkid -s UUID -o value /dev/loop22p1) /srv/shared ext4 noexec,noatime 0 2
UUID=$(blkid -s UUID -o value /dev/loop22p2) none swap sw,pri=10 0 0
/swapfile none swap sw,pri=5 0 0
EOF
systemctl daemon-reload
mount -a
swapon -a
```

- The swap with the higher priority goes first. With the same priority, Linux uses both together
- The name of a disk, such as `/dev/loop22`, can change after a restart. The UUID does not

## 4. Confirm

```bash
findmnt --verify
findmnt /srv/shared
swapon --show
```

## Good to know

- The swap file must be closed to the others (`600`), because it has what was in the memory.
- On Btrfs and other filesystems with copies, a swap file needs special care: read `man swapon`.
- `noexec` does not stop `bash /srv/shared/script.sh`. It stops only the direct run.
- `tune2fs -l <disk>` shows the settings of ext4, and `tune2fs -m 1 <disk>` keeps less space for root.

## Read more

- `man parted`, `man fstab`, `man swapon`
- [fstab(5)](https://manpages.ubuntu.com/manpages/noble/man5/fstab.5.html)
