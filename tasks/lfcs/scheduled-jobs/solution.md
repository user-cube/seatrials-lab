# Run jobs at the right time

cron is one line for each job. A systemd timer needs two files, but it has a log, a state, and it can run a job that it missed.

Run every command on `lab-cp`, as root: `sudo -i`.

## 1. Change the crontab of the user

`crontab -e -u backup` opens it in an editor. Remove the line of `clean-old`, and add the last one:

```text
MAILTO=""
0 6 1 * * /usr/bin/true monthly
30 2 * * 1-5 /usr/local/bin/backup-shop
```

Or do the same without an editor:

```bash
(crontab -l -u backup | grep -v clean-old; echo '30 2 * * 1-5 /usr/local/bin/backup-shop') | crontab -u backup -
```

The five fields are minute, hour, day of the month, month and day of the week.

## 2. Create the service and the timer

```bash
cat > /etc/systemd/system/report.service <<'EOF'
[Unit]
Description=Report of the shop

[Service]
Type=oneshot
ExecStart=/usr/local/bin/report-shop
EOF
cat > /etc/systemd/system/report.timer <<'EOF'
[Unit]
Description=Report of the shop, every 15 minutes

[Timer]
OnCalendar=*:00/15
Persistent=true

[Install]
WantedBy=timers.target
EOF
systemctl daemon-reload
systemctl enable --now report.timer
```

- A timer starts the service with the same name
- `Persistent=true` runs the job at the start, when the machine was off at its time
- Enable the timer, and not the service

## 3. Confirm

```bash
crontab -l -u backup
systemd-analyze calendar --iterations=4 '*:00/15'
systemctl list-timers report.timer
```

## Good to know

- `journalctl -u cron` shows the jobs that cron started.
- cron has a short `PATH`. Write the whole path of each program.
- The files in `/etc/cron.d` have one more field, the user, before the command.
- For one time only, use `at 22:00` or `systemd-run --on-active=2h <command>`.

## Read more

- `man 5 crontab`, `man systemd.timer`, `man systemd.time`
- [systemd.timer(5)](https://manpages.ubuntu.com/manpages/noble/man5/systemd.timer.5.html)
