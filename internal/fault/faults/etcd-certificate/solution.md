# etcd did not start

The flag `--cert-file` of etcd named a file that does not exist. Without etcd, the API server can not work, so `kubectl` gets no answer.

1. On `open-cp1`, the containers show that the API server is not the only one that stops:

```bash
seatrials ssh open-cp1
sudo crictl ps -a
sudo crictl logs $(sudo crictl ps -a -q --name etcd | head -1)
```

2. Compare the path with the files of the folder, and correct it:

```bash
sudo ls /etc/kubernetes/pki/etcd
sudo sed -i 's#/etcd/etcd-server.crt#/etcd/server.crt#' /etc/kubernetes/manifests/etcd.yaml
```

3. The kubelet starts etcd again, and the API server comes back after it. This can take 1 or 2 minutes:

```bash
kubectl get nodes
```

Read more: [Troubleshooting clusters](https://kubernetes.io/docs/tasks/debug/debug-cluster/)
