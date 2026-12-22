# Find the Pod that uses the most CPU

The metrics-server runs, but it gets no numbers from the kubelets. It looks for them by their host names, which the Pods can not resolve, and it does not trust their certificates.

Run every command on `cka-cp`.

## 1. Look at the metrics-server

```bash
kubectl get pods -n kube-system -l k8s-app=metrics-server
kubectl logs -n kube-system deploy/metrics-server
```

The Pod runs but is not ready. The logs say:

```
Failed to scrape node ... dial tcp: lookup cka-w1 on 10.96.0.10:53: no such host
```

`--kubelet-preferred-address-types=Hostname` makes it use the names of the nodes. They are only in `/etc/hosts` of the nodes, and the Pods use CoreDNS. Use the IP address of each node instead.

## 2. Correct the arguments

```bash
kubectl edit deployment metrics-server -n kube-system
```

In `args`, change `Hostname` to `InternalIP`, add the line `--kubelet-insecure-tls`, and leave the others as they are:

```yaml
args:
  - --kubelet-preferred-address-types=InternalIP
  - --kubelet-insecure-tls
```

Look at the logs of the new Pod. Without `--kubelet-insecure-tls`, they say:

```
x509: cannot validate certificate for 10.110.0.12 because it doesn't contain any IP SANs
```

kubeadm makes a certificate for each kubelet that is signed by the kubelet itself, not by the cluster, and without its IP address. `--kubelet-insecure-tls` tells the metrics-server not to check it. This is fine in a lab. In production, turn on `serverTLSBootstrap` in the kubelet, and approve its certificate requests.

## 3. Find the busiest Pod

Wait for the new Pod, and then about 30 seconds more for its first numbers:

```bash
kubectl rollout status deployment/metrics-server -n kube-system
```

Until then, `kubectl top` says `Metrics API not available`. Try again until it shows both nodes:

```bash
kubectl top nodes
kubectl top pods -n batch --sort-by=cpu
```

When you see the numbers, write the first name in the file. If you do it too early, the file is empty, so look at what the command prints:

```bash
kubectl top pods -n batch --sort-by=cpu --no-headers | head -1 | awk '{print $1}' | sudo tee /opt/top-pod.txt
```

## Good to know

- `kubectl top` needs the metrics-server: it shows the use of the last minute, not the requests or the limits.
- `--sort-by=cpu` and `--sort-by=memory` sort the list, and `--containers` shows each container.
