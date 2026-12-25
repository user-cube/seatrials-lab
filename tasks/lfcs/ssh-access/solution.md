# Make the access with SSH safer

First the key, then the test, and only then close the door for the passwords.

## 1. Give a name to the connection

On `lab-cp`, as root:

```bash
cat > /etc/ssh/ssh_config.d/files.conf <<'EOF'
Host files
  HostName lab-w1
  User ana
EOF
ssh-keyscan -t ed25519 lab-w1 > /etc/ssh/ssh_known_hosts
```

- Everybody on `lab-cp` can now write only `ssh files`. The file `config` in the SSH folder of a user does the same for one person
- `ssh-keyscan` keeps the key of the server, so there is no question the first time. On a real network, compare it with the key on the server

## 2. Create the key, and copy it to the server

```bash
su - ana -c 'ssh-keygen -q -t ed25519 -N "" <<< ""'
su - ana -c 'sshpass -p harbour-2026 ssh-copy-id files'
su - ana -c 'ssh -o BatchMode=yes files hostname'
```

- The first command creates the key with its default name, and with no password
- By hand, `ssh-copy-id files` asks for the password of Ana
- `BatchMode=yes` never asks anything, so the last command shows that the key works

## 3. Close the server

On `lab-w1`, as root:

```bash
grep -rE '^(PasswordAuthentication|PermitRootLogin)' /etc/ssh/sshd_config /etc/ssh/sshd_config.d
```

For sshd, **the first value wins**, and `sshd_config.d` comes first, in the order of the names. `10-old.conf` says `yes`, so a file with a later name would do nothing.

```bash
rm /etc/ssh/sshd_config.d/10-old.conf
cat > /etc/ssh/sshd_config.d/00-access.conf <<'EOF'
PasswordAuthentication no
KbdInteractiveAuthentication no
PermitRootLogin no
AllowGroups remote
EOF
usermod -aG remote ana
sshd -t
systemctl reload ssh
```

`sshd -t` looks for mistakes in the files. Always run it before the reload.

## 4. Confirm

```bash
sshd -T | grep -E '^(passwordauthentication|permitrootlogin|allowgroups)'
```

And on `lab-cp`:

```bash
su - ana -c 'ssh files hostname'
```

## Good to know

- A reload does not close the sessions that are open. Test in a new terminal, and keep the old one.
- sshd refuses a key when others can write in the home of the user. `journalctl -u ssh` says so.
- `ssh -L 8080:localhost:80 files` brings a port of the server to your machine. `ssh -J <jump> <server>` enters through another machine.
- `Match User tom` at the end of the file gives other rules to one user.

## Read more

- `man sshd_config`, `man ssh_config`, `man ssh-keygen`
- [sshd_config(5)](https://manpages.ubuntu.com/manpages/noble/man5/sshd_config.5.html)
