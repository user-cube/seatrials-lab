# Use the accounts of a directory

SSSD asks the LDAP server, and keeps the answers. NSS uses it to know the users, and PAM to check the passwords.

Run every command on `lab-cp`, as root: `sudo -i`.

## 1. Look at the server

```bash
ldapsearch -x -H ldap://lab-w1 -b dc=shop,dc=internal uid=maria
```

## 2. Configure SSSD

```bash
cat > /etc/sssd/sssd.conf <<'EOF'
[sssd]
services = nss, pam
domains = shop

[domain/shop]
id_provider = ldap
auth_provider = ldap
ldap_uri = ldap://lab-w1
ldap_search_base = dc=shop,dc=internal
ldap_id_use_start_tls = true
ldap_tls_cacert = /etc/ssl/certs/shop-ldap.crt
cache_credentials = true
EOF
chmod 600 /etc/sssd/sssd.conf
sssctl config-check
```

- SSSD does not start when others can read this file
- SSSD never sends a password without encryption. `ldap_id_use_start_tls` also encrypts the other questions

## 3. Create the home folders, and start it

```bash
pam-auth-update --enable mkhomedir
systemctl enable sssd
systemctl restart sssd
```

The package already added `sss` to `/etc/nsswitch.conf` and to PAM.

## 4. Confirm

```bash
timeout 20 bash -c 'until id maria; do sleep 1; done'
getent group sailors
```

```bash
login maria
```

`login` asks for the password, as in a real session. `su - maria` as root does not ask, so it does not test the password.

## Good to know

- `getent passwd` without a name does not list the users of the directory. This is normal, to protect the server.
- `sss_cache -E` forgets the old answers. The logs are in `/var/log/sssd`.
- `cache_credentials` lets a user enter when the server is off, after one good login.
- On Fedora and Red Hat: `authselect select sssd with-mkhomedir`.

## Read more

- `man sssd.conf`, `man sssd-ldap`, `man nsswitch.conf`
- [sssd-ldap(5)](https://manpages.ubuntu.com/manpages/noble/man5/sssd-ldap.5.html)
