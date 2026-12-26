# Change a virtual machine

libvirt keeps two descriptions of a machine: the one that runs now, and the one for the next start. `--config` changes the second.

Run every command on `lab-cp`, as root: `sudo -i`.

## 1. Change the size

```bash
virsh destroy billing
virsh setvcpus billing 2 --maximum --config
virsh setvcpus billing 2 --config
virsh setmaxmem billing 256M --config
virsh setmem billing 256M --config
```

- `virsh destroy` only turns the machine off, as if you pull the cable. The machine and its disk stay. With an operating system inside, use `virsh shutdown`
- The maximum can not change while the machine runs, and the values can not be over the maximum

## 2. Add the disk

```bash
virsh vol-create-as default billing-data 1G --format qcow2
virsh attach-disk billing "$(virsh vol-path billing-data --pool default)" vdb --subdriver qcow2 --config
```

## 3. Start it, now and with the host

```bash
virsh autostart billing
virsh start billing
```

## 4. Remove the old machine

```bash
virsh domblklist old-billing
```

```bash
virsh undefine old-billing --remove-all-storage --nvram 2>/dev/null || virsh undefine old-billing --remove-all-storage
```

It is already off. `--nvram` is only for the machines that start with UEFI.

## 5. Confirm

```bash
virsh list --all --autostart
virsh dominfo billing
virsh domblklist billing
```

## Good to know

- `virsh edit <name>` opens the whole description in an editor. `virsh dumpxml <name>` shows it.
- For a disk now and later, in a machine that runs, use `--live --config` together.
- `virsh console <name>` opens the console, and Ctrl+] leaves it.
- `virsh snapshot-create-as <name> before-update` keeps the state of a machine before a change.

## Read more

- `man virsh`, `man virt-install`
- [virsh(1)](https://manpages.ubuntu.com/manpages/noble/man1/virsh.1.html)
