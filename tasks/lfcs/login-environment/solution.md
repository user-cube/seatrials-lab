# Prepare the sessions of the users

A login reads `/etc/profile` and the files of `/etc/profile.d`, for everybody, and then the files in the home of the user.

Run every command on `lab-cp`, as root: `sudo -i`.

## 1. Prepare all the sessions

```bash
cat > /etc/profile.d/shop.sh <<'EOF'
export SHOP_REGION=eu-west
export PATH="$PATH:/opt/shop/bin"
EOF
```

## 2. Prepare the session of one user

```bash
echo "alias ll='ls -la'" >> /home/ana/.bash_aliases
chown ana: /home/ana/.bash_aliases
```

On Ubuntu, `.profile` reads `.bashrc`, and this one reads `.bash_aliases`. You can also write the alias at the end of `.bashrc`.

## 3. Prepare the home of the new users

```bash
echo 'Be kind' > /etc/skel/RULES.txt
```

`useradd -m` copies everything in `/etc/skel`. The users that exist already do not get it.

## 4. Set the limits

```bash
cat > /etc/security/limits.d/students.conf <<'EOF'
@students  -     nproc   100
@students  soft  nofile  2048
@students  hard  nofile  4096
EOF
```

- `@` means a group. Without it, the name is a user
- The person can raise the `soft` limit up to the `hard` one. `-` sets both

## 5. Confirm

```bash
su - ana -c shop-info
su - rui -c 'ulimit -Su; ulimit -Hu; ulimit -Sn; ulimit -Hn'
```

The limits are for the new sessions. `su -` with the `-` makes a new login.

## Good to know

- `/etc/environment` also gives variables to everybody, but it is not a script: only lines with `NAME=value`.
- A program that cron or systemd starts does not read these files.
- `ulimit -a` shows all the limits of the session, and `/proc/<pid>/limits` the ones of a process.
- `loginctl` lists the sessions, and `systemctl set-property user-1001.slice MemoryMax=1G` limits everything that one user runs together.

## Read more

- `man bash` (the part INVOCATION), `man limits.conf`
- [limits.conf(5)](https://manpages.ubuntu.com/manpages/noble/man5/limits.conf.5.html)
