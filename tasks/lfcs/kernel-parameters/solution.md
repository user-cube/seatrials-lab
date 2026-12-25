# Change the parameters of the kernel

`sysctl -w` changes a parameter now. A file in `/etc/sysctl.d` changes it at each start. The files run in the order of their names, and the last one wins.

Run every command on `lab-cp`, as root: `sudo -i`.

## 1. Find who sets the old value

```bash
grep -r swappiness /etc/sysctl.conf /etc/sysctl.d /usr/lib/sysctl.d
```

Two files set it: `60-swap.conf` says 10, and `99-zz-vendor.conf`, which comes later, says 80.

## 2. Write the values that stay

```bash
sed -i '/vm.swappiness/d' /etc/sysctl.d/99-zz-vendor.conf
echo 'net.ipv4.ip_forward = 1' > /etc/sysctl.d/70-router.conf
sysctl --system
```

- The first command takes only this line out of the vendor's file, and the other parameters stay
- `sysctl --system` reads all the files again, in the same order as at the start

## 3. Change one value only for now

```bash
sysctl -w fs.inotify.max_user_watches=300000
```

## 4. Confirm

```bash
sysctl net.ipv4.ip_forward vm.swappiness fs.inotify.max_user_watches
systemd-analyze cat-config sysctl.d | grep -E 'ip_forward|swappiness'
```

## Good to know

- `sysctl -a | grep <word>` finds the name of a parameter.
- Each parameter is also a file: `vm.swappiness` is `/proc/sys/vm/swappiness`.
- `sysctl -p <file>` reads only one file. A later file can still win at the next start.
- The parameters of the boot itself, such as `quiet`, are in `/etc/default/grub`. Run `update-grub` after you change them.

## Read more

- `man sysctl.d`
- [sysctl.d(5)](https://manpages.ubuntu.com/manpages/noble/man5/sysctl.d.5.html)
- [sysctl(8)](https://manpages.ubuntu.com/manpages/noble/man8/sysctl.8.html)
