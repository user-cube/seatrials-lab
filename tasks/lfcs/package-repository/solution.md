# Install software from another repository

apt trusts a repository because of its key. `signed-by` says which key is for which repository.

Run every command on `lab-cp`, as root: `sudo -i`.

## 1. Add the repository

```bash
install -d -m 0755 /etc/apt/keyrings
curl -fsS http://lab-w1:8000/shop.asc -o /etc/apt/keyrings/shop.asc
echo 'deb [signed-by=/etc/apt/keyrings/shop.asc] http://lab-w1:8000/ ./' > /etc/apt/sources.list.d/shop.list
apt-get update
```

## 2. Install one version, and keep it

```bash
apt-cache madison shop-agent
apt-get install -y shop-agent=1.1
apt-mark hold shop-agent
```

`apt-cache madison` lists the versions. Without `=1.1`, apt installs 2.0.

## 3. Repair a package

```bash
dpkg --verify tree
```

A `5` in the third column means that the file is not the one of the package. Install the package again:

```bash
apt-get install -y --reinstall tree
```

## 4. Find the package of a file

```bash
dpkg -S "$(readlink -f /usr/bin/whatis)" | cut -d: -f1 | tee /opt/owner.txt
```

`readlink -f` follows the links until the real file.

## 5. Confirm

```bash
shop-agent
apt-mark showhold
tree --version
```

## Good to know

- `dpkg -L <package>` lists the files of a package, and `dpkg -S <file>` does the opposite.
- `apt-file search <file>` also finds packages that are not installed.
- A key in `/etc/apt/trusted.gpg.d` is good for every repository. This is why `signed-by` is better.
- On Fedora and Red Hat: `dnf install`, `dnf versionlock`, `rpm -qf <file>`, `rpm -V <package>`, and the repositories are in `/etc/yum.repos.d`.

## Read more

- `man sources.list`, `man apt-mark`, `man dpkg`
- [sources.list(5)](https://manpages.ubuntu.com/manpages/noble/man5/sources.list.5.html)
