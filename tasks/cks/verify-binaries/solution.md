# Find the binary that somebody changed

A checksum changes completely when one byte of a file changes. Compare the checksum of your file with the one that the project publishes, and you know if it is the same file.

Run every command on `lab-cp`.

## 1. Compare the three checksums

```bash
cd /opt/tools
url=https://dl.k8s.io/release/$(cat VERSION)/bin/linux/$(dpkg --print-architecture)
for b in kubeadm kubectl kubelet; do echo "$(curl -sL $url/$b.sha256)  $b"; done | sha256sum -c
```

Two lines say `OK`, and one says `FAILED`. The published file has only the checksum, so `echo` adds the name. `sha256sum -c` needs both, with two spaces between them.

You can also do it one by one, and compare the two lines:

```bash
curl -L $url/kubectl.sha256; echo
sha256sum kubectl
```

## 2. Write the name, and delete the file

Put the name with `FAILED` in the place of `NAME`:

```bash
echo NAME | sudo tee changed.txt
sudo rm NAME
```

## 3. Confirm

```bash
ls /opt/tools
cat /opt/tools/changed.txt
```

## Good to know

- Do not run the binary to see its version. It can show the right version and still do something else.
- Get the checksum from the project, not from the place that gave you the file. Who changed the file can also change the checksum next to it.
- `sha512sum` works in the same way. Some projects publish that checksum.
- A checksum says that the file is the same. A signature also says who published it. Kubernetes signs its binaries, and `cosign verify-blob` checks them.

## Read more

- [Install kubectl and validate the binary](https://kubernetes.io/docs/tasks/tools/install-kubectl-linux/)
- [Verify Signed Kubernetes Artifacts](https://kubernetes.io/docs/tasks/administer-cluster/verify-signed-artifacts/)
