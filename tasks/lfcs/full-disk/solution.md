# Free the space of a disk

`df` asks the filesystem, and `du` adds the files that it finds. When the numbers are different, a process still has a file that somebody deleted.

Run every command on `lab-cp`, as root: `sudo -i`.

## 1. Compare the two numbers

```bash
df -h /srv/logs
du -sh /srv/logs
du -ah /srv/logs | sort -h | tail -5
```

- `du` also sees the hidden folders: there is a big file in `.cache`
- `df` says much more than `du`, so there is also a deleted file

## 2. Remove the big file

It is a memory dump of a program that failed, and nobody uses it:

```bash
file /srv/logs/.cache/old/core.1187
lsof /srv/logs/.cache/old/core.1187
```

```bash
rm /srv/logs/.cache/old/core.1187
```

## 3. Free the deleted file

```bash
lsof +L1 /srv/logs || true
systemctl restart collector
```

`+L1` lists the open files that have no name any more. The space comes back when the process closes the file, so restart its service.

## 4. Stop it from happening again

```bash
cat > /etc/logrotate.d/shop <<'EOF'
/srv/logs/app.log {
    daily
    size 10M
    rotate 5
    compress
    missingok
    notifempty
}
EOF
logrotate -d /etc/logrotate.d/shop
```

`-d` only shows what it would do. A timer of systemd, `logrotate.timer`, runs it every day.

## 5. Confirm

```bash
df -h /srv/logs
systemctl status collector logrotate.timer --no-pager
```

## Good to know

- "No space left", but `df -h` has space? Look at `df -i`: there are no more inodes, because of too many small files.
- `size` changes the file only because of its size. `maxsize` also changes it when the day ends.
- When the program keeps its log open, add `copytruncate`, or a `postrotate` that reloads it.
- `journalctl --vacuum-size=200M` makes the journal of systemd smaller.

## Read more

- `man df`, `man du`, `man lsof`, `man logrotate`
- [logrotate(8)](https://manpages.ubuntu.com/manpages/noble/man8/logrotate.8.html)
