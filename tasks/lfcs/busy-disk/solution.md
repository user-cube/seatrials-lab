# Find who uses the disk

`iostat` says that a disk is busy, and `pidstat -d` or `iotop` say which process does it. Then systemd can give a limit to its service.

Run every command on `lab-cp`, as root: `sudo -i`.

## 1. Look at the disk, and then at the processes

```bash
iostat -xz 2 2
pidstat -d 5 1
```

The column `kB_wr/s` has the process that writes the most. All of them are the same program, `lab-writer`, so its name does not help. The PID does:

```bash
pid=$(pidstat -d 5 1 | awk '/Average/ && $4 ~ /^[0-9.]+$/ { print $5, $3 }' | sort -n | tail -1 | cut -d' ' -f2)
name=$(ps -o unit= -p "$pid" | xargs basename -s .service)
echo "$name" | tee /opt/busiest.txt
```

`ps -o unit=` gives the service of a process.

## 2. Give it a limit

```bash
systemctl set-property "$name" IOWriteBandwidthMax="/var/tmp 2M"
```

- `set-property` works at once, and writes a file, so the limit stays after a restart
- The path can be a disk or a folder. systemd finds the disk of the folder

## 3. Confirm

```bash
systemctl show "$name" -p IOWriteBandwidthMax
pidstat -d 5 1
```

## Good to know

- `iotop -o` shows only the processes that use the disk now.
- In `iostat -x`, look at `%util` and at `w_await`, the time that each write waits.
- `systemd-cgtop -i` shows the same by service.
- `IOWeight=50` is softer than a limit: the service only waits when others want the disk too.

## Read more

- `man pidstat`, `man iostat`, `man systemd.resource-control`
- [systemd.resource-control(5)](https://manpages.ubuntu.com/manpages/noble/man5/systemd.resource-control.5.html)
