# containerd did not run on {{node}}

The kubelet needs a container runtime. The service `containerd` was stopped and disabled, so the node stopped being `Ready`.

1. The conditions of the node, and the log of the kubelet, name the runtime:

```bash
kubectl describe node {{node}}
seatrials ssh {{node}}
sudo journalctl -u kubelet -n 20 --no-pager
systemctl status containerd
```

2. Start it, now and after each restart of the node:

```bash
sudo systemctl enable --now containerd
```

3. After some seconds, `kubectl get nodes` shows `Ready`.

Read more: [Container runtimes](https://kubernetes.io/docs/setup/production-environment/container-runtimes/)
