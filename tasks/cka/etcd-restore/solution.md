# Restore etcd from a snapshot

Do every step on `lab-cp`. Only the last command of step 4 also runs on `lab-w1`.

## 1. Find how etcd runs

```bash
sudo grep -E 'data-dir|listen-client|cert-file|key-file|trusted-ca' /etc/kubernetes/manifests/etcd.yaml
```

You need the address, the data folder and the three certificate files: `--trusted-ca-file`, `--cert-file` and `--key-file`.

## 2. Save the current state

Use the three files from step 1. In a cluster made with kubeadm, they are in `/etc/kubernetes/pki/etcd`:

```bash
sudo etcdctl --endpoints=https://127.0.0.1:2379 \
  --cacert=/etc/kubernetes/pki/etcd/ca.crt \
  --cert=/etc/kubernetes/pki/etcd/server.crt \
  --key=/etc/kubernetes/pki/etcd/server.key \
  snapshot save /opt/backup/before-restore.db
```

Check that the file is valid:

```bash
sudo etcdutl snapshot status /opt/backup/before-restore.db -w table
```

## 3. Restore the backup to a new folder

Stop the control plane first. The kubelet stops a static Pod when its file leaves the folder:

```bash
sudo mkdir -p /root/manifests
sudo sh -c 'mv /etc/kubernetes/manifests/*.yaml /root/manifests/'
sudo crictl ps
```

Wait until `etcd` and `kube-apiserver` are not in the list. Then restore:

```bash
sudo etcdutl snapshot restore /opt/backup/etcd.db \
  --data-dir /var/lib/etcd-restored --bump-revision 1000000000 --mark-compacted
```

A restore takes the cluster back in time. The last two options make every client, such as the kubelet, read the state again.

## 4. Start etcd with the new folder

Still on `lab-cp`, edit the file of etcd:

```bash
sudo vim /root/manifests/etcd.yaml
```

Near the end, find the volume `etcd-data`, and change only its `path`, from `/var/lib/etcd` to `/var/lib/etcd-restored`:

```yaml
  - hostPath:
      path: /var/lib/etcd-restored
      type: DirectoryOrCreate
    name: etcd-data
```

Do not change `--data-dir` or `mountPath`: they are the path inside the container.

Put the files back, also on `lab-cp`:

```bash
sudo sh -c 'mv /root/manifests/*.yaml /etc/kubernetes/manifests/'
```

Then restart the kubelet on `lab-cp`, and also on `lab-w1`, so both run the Pods of the backup again:

```bash
sudo systemctl restart kubelet
```

## 5. Confirm

On `lab-cp`, `kubectl` answers again in about 1 minute:

```bash
kubectl get all,configmap -n shop
```

## Read more

- [Operating etcd clusters for Kubernetes](https://kubernetes.io/docs/tasks/administer-cluster/configure-upgrade-etcd/)
- [etcd disaster recovery](https://etcd.io/docs/v3.6/op-guide/recovery/)
