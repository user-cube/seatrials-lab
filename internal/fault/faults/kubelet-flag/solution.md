# The kubelet of {{node}} had a flag that does not exist

`/etc/default/kubelet` had `--max-pod=110`. The kubelet does not know this flag, so it stops at once, and systemd starts it again and again.

1. Find the node and the reason:

```bash
kubectl get nodes
seatrials ssh {{node}}
systemctl status kubelet
sudo journalctl -u kubelet -n 20 --no-pager
```

2. Take the flag out of the file, and restart the service:

```bash
sudo sed -i 's/ --max-pod=110//' /etc/default/kubelet
sudo systemctl restart kubelet
```

3. After some seconds, `kubectl get nodes` shows `Ready`.

Read more: [Troubleshooting clusters](https://kubernetes.io/docs/tasks/debug/debug-cluster/)
