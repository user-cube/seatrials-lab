# Recover a filesystem

ext4 keeps copies of its superblock, the block that describes the filesystem. When the first one is lost, a copy can repair it.

Run every command on `lab-cp`, as root: `sudo -i`.

## 1. See the problem

```bash
mount /dev/loop20 /srv/data
file -s /dev/loop20
```

The disk has no filesystem that `mount` knows: the first block is all zeros.

## 2. Find the copies

```bash
mke2fs -n -b 4096 /dev/loop20
```

**`-n` is essential**: it only shows what it would do. The copies are in the blocks 32768, 65536 and others.

## 3. Repair with a copy

```bash
e2fsck -y -b 32768 -B 4096 /dev/loop20 || [ $? -le 2 ]
```

`e2fsck` ends with 1 when it corrected something, so this is not an error. It also writes the first superblock again.

## 4. Correct /etc/fstab

```bash
uuid=$(blkid -s UUID -o value /dev/loop20)
sed -i '\#/srv/data#d' /etc/fstab
echo "UUID=$uuid /srv/data ext4 defaults,nofail 0 2" >> /etc/fstab
systemctl daemon-reload
mount /srv/data
```

- The old line had another UUID, so the mount would fail at each start
- `nofail` lets the machine start when the disk is missing. Without it, the start ends in the emergency mode

## 5. Confirm

```bash
findmnt --verify
ls /srv/data/customers | wc -l
```

## Good to know

- Check a filesystem only when it is not mounted.
- Copy the disk first when the data is important: `dd if=/dev/loop20 of=/other/copy.img`.
- XFS has another tool: `xfs_repair`.
- When a machine stops in the emergency mode, enter with the root password, run `mount -o remount,rw /`, and correct `/etc/fstab`. In a container or a VM without a password, start with `systemd.unit=rescue.target`.

## Read more

- `man e2fsck`, `man mke2fs`, `man fstab`
- [e2fsck(8)](https://manpages.ubuntu.com/manpages/noble/man8/e2fsck.8.html)
