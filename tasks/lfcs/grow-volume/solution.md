# Give more space to an application

LVM has three levels: the disks (physical volumes) fill a group, and the logical volumes take space from the group. So a volume can grow on a second disk.

Run every command on `lab-cp`, as root: `sudo -i`.

## 1. See the levels

```bash
pvs; vgs; lvs
df -h /srv/app
```

`VFree` of the group is 0, so there is nothing to give.

## 2. Add the disk to the group

```bash
vgextend data /dev/loop21
```

This also prepares the disk, as `pvcreate` does.

## 3. Make the volume bigger

```bash
lvextend -r -L 750M data/app
```

`-r` also makes the filesystem bigger. Without it, the volume grows and the files see no more space. ext4 and XFS grow while they are mounted.

## 4. Create the volume for the logs

```bash
lvcreate -y -n logs -L 320M data
mkfs.xfs /dev/data/logs
mkdir -p /srv/logs
echo '/dev/data/logs /srv/logs xfs defaults 0 0' >> /etc/fstab
systemctl daemon-reload
mount /srv/logs
```

## 5. Confirm

```bash
df -h /srv/app /srv/logs
lvs -o +devices
```

## Good to know

- XFS needs at least 300 MB. ext4 has no such limit.
- LVM rounds up to whole pieces (extents) of 4 MiB.
- ext4 can shrink, but only when it is not mounted: `lvreduce -r`. XFS can not shrink.
- `lvcreate -s -n before -L 100M data/app` keeps the state of a volume, for example before an upgrade.
- To take a disk away: `pvmove /dev/loop20`, and then `vgreduce data /dev/loop20`.

## Read more

- `man lvm`, `man lvextend`, `man vgextend`
- [lvextend(8)](https://manpages.ubuntu.com/manpages/noble/man8/lvextend.8.html)
