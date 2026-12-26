# Share a folder between users

The normal permissions have one owner, one group and the others. An ACL adds more users and groups, and a default ACL goes to each new file.

Run every command on `lab-cp`, as root: `sudo -i`.

## 1. Close the folder to the others

```bash
chmod -R o= /srv/design
```

## 2. Give the permissions, now and for the new files

```bash
setfacl -R -m g:design:rwX,u:eva:rX /srv/design
setfacl -R -d -m g:design:rwX,u:eva:rX,o::- /srv/design
```

- The capital `X` gives the permission to enter the folders, and does not turn the files into programs
- The first command changes what exists. The second one, with `-d`, writes the default for the new files. You need both

## 3. Confirm

```bash
getfacl /srv/design
su ana -c 'touch /srv/design/test'
su rui -c 'echo ok >> /srv/design/test' && rm /srv/design/test
```

```bash
su eva -c 'cat /srv/design/colors.txt'
su guest -c 'ls /srv/design'
```

## Good to know

- `ls -l` shows a `+` at the end of the permissions when there is an ACL.
- The `mask` in `getfacl` is the maximum for the groups and the other users. `chmod g=r` changes it, and can take away what the ACL gives.
- Without ACLs, `chmod g+s <folder>` gives the group of the folder to the new files. But they are only to read for the group, unless the `umask` is `002`.
- `setfacl -b <file>` removes the ACL. `chmod +t <folder>` lets only the owner delete each file, as in `/tmp`.

## Read more

- `man setfacl`, `man getfacl`, `man acl`
- [acl(5)](https://manpages.ubuntu.com/manpages/noble/man5/acl.5.html)
