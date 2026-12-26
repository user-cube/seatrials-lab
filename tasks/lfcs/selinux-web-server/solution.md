# Let a web server work with SELinux

SELinux gives a type to each process, file and port. nginx runs with the type `httpd_t`, and the policy says which files, ports and connections this type can use. The new folder, the new port and the connection to the other service are not on its list.

Run every command on `lab-cp`, as root: `sudo -i`.

## 1. See what it refuses

```bash
getenforce
nginx -t
systemctl status nginx --no-pager
ausearch -m avc -ts boot -c nginx -i
```

`nginx -t` finds no mistake, because you run it as root without limits. The service has the limits. The last command shows the refusal: `denied { name_bind }`, for the port 8099. Without `-c nginx`, it also shows what the policy only logs for other programs.

## 2. Allow the port

```bash
semanage port -l | grep ^http_port_t
semanage port -a -t http_port_t -p tcp 8099
systemctl restart nginx
curl -i http://localhost:8099/
```

nginx starts, and answers `403 Forbidden`.

`semanage` can write a line about a user `sddm` that does not exist. It is only a warning.

## 3. Give the folder its type

Compare it with the default folder of a web server:

```bash
ls -Zd /srv/shop /var/www/html
```

`/srv/shop` is `var_t`, and the other one is `httpd_sys_content_t`, which nginx can only read. Write the rule, and then use it:

```bash
semanage fcontext -a -t httpd_sys_content_t '/srv/shop(/.*)?'
restorecon -Rv /srv/shop
curl http://localhost:8099/
```

`chcon` changes the type too, but the next `restorecon` takes it back.

## 4. Allow the connection to the other service

```bash
curl -i http://localhost:8099/stock/
tail -1 /var/log/nginx/error.log
```

It answers `502 Bad Gateway`: nginx can not open a connection to port 9000. The policy has a switch for this, a boolean:

```bash
semanage boolean -l | grep httpd_can_network
setsebool -P httpd_can_network_connect on
```

Without `-P`, it lasts only until the restart.

## 5. Confirm

```bash
curl http://localhost:8099/ http://localhost:8099/stock/
ps -eZ | grep nginx
getenforce
```

## Good to know

- `setenforce 0` is a test, and not a repair: when the problem goes away, SELinux was the cause. Go back with `setenforce 1`.
- `ausearch -m avc -ts recent | audit2why` explains a refusal, and often names the boolean.
- `audit2allow` writes a rule of your own. Use it only when no type and no boolean fits.
- Ubuntu uses AppArmor. This machine has SELinux only for the task, and it blocks only the web server. On Fedora and Red Hat it comes with the system, for every service.

## Read more

- `man semanage-port`, `man semanage-fcontext`, `man setsebool`, `man restorecon`
- [semanage-fcontext(8)](https://manpages.ubuntu.com/manpages/noble/man8/semanage-fcontext.8.html)
