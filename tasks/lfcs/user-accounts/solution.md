# Prepare the accounts of a team

`useradd` creates the account, `chage` controls the dates, and `sudo` gives one command and not everything.

Run every command on `lab-cp`, as root: `sudo -i`.

## 1. Create the group and the users

```bash
groupadd -g 3000 web
useradd -u 3001 -m -s /bin/bash -G web ana
useradd -u 3002 -M -s /usr/sbin/nologin -G web -e 2027-12-31 rui
```

- `-G` is for the other groups. `-g` would change the main one
- `-m` creates the home folder, and `-M` does not

## 2. Control the password

```bash
chage -M 90 -W 14 ana
chage -l ana
```

`passwd ana` gives her a password. She can change it at the first login with `chage -d 0 ana`.

## 3. Close an account

```bash
usermod --lock --expiredate 1 --shell /usr/sbin/nologin tom
rm /etc/sudoers.d/tom
```

`--lock` closes only the password, and an SSH key would still work. A date in the past closes the whole account.

## 4. Give one command to the group

```bash
cat > /etc/sudoers.d/web <<'EOF'
%web ALL=(root) NOPASSWD: /usr/bin/systemctl restart nginx
EOF
chmod 440 /etc/sudoers.d/web
visudo -c
```

`visudo -c` looks for mistakes. With a mistake, sudo can stop working for everybody, so use `visudo -f /etc/sudoers.d/web` to write the file.

## 5. Confirm

```bash
id ana; id rui
sudo -l -U ana
chage -l tom
```

## Good to know

- `userdel -r tom` deletes the user and the files. Look for other files first: `find / -user tom`.
- `usermod -G web ana` without `-a` takes her out of all the other groups. Use `usermod -aG`.
- The defaults for new users are in `/etc/login.defs` and `/etc/default/useradd`, and the files of a new home are in `/etc/skel`.
- A `*` in a sudo rule accepts much more than you think. Write the whole command.

## Read more

- `man useradd`, `man chage`, `man sudoers`
- [sudoers(5)](https://manpages.ubuntu.com/manpages/noble/man5/sudoers.5.html)
