# Repair a cluster that nobody can connect to

The certificate of the API server ended. `kubeadm` makes certificates that are valid for 1 year, and renews them when you upgrade the cluster. A cluster without an upgrade for a year stops like this.

Run every command on `lab-cp`, as your own user.

## 1. Read the error

```bash
kubectl get nodes
```

It says `x509: certificate has expired or is not yet valid`. The API server answers, but `kubectl` does not trust its certificate.

## 2. Find which certificate ended

```bash
sudo kubeadm certs check-expiration
```

It first says that it can not read the configuration from the cluster, which is normal here. In the table, `apiserver` is `<invalid>`. The others are valid for months.

`openssl` shows the same for one file:

```bash
sudo openssl x509 -in /etc/kubernetes/pki/apiserver.crt -noout -dates
```

## 3. Renew it

```bash
sudo kubeadm certs renew apiserver
```

It keeps the names and the addresses of the old certificate, and the certificate authority is the same. So the kubeconfig files still work.

`sudo kubeadm certs renew all` also works here. It renews the kubeconfig files in `/etc/kubernetes` too, and then the control plane components need a restart.

## 4. Restart the API server

It is a static Pod. Stop its container, and the kubelet starts it again:

```bash
sudo crictl stop $(sudo crictl ps -q --name kube-apiserver)
```

## 5. Confirm

This can take 1 minute:

```bash
kubectl get nodes
kubectl get pods -n kube-system
sudo kubeadm certs check-expiration
```

If the scheduler or the controller manager is in `CrashLoopBackOff`, wait. The kubelet starts it again in a few minutes.

## Read more

- [Certificate management with kubeadm](https://kubernetes.io/docs/tasks/administer-cluster/kubeadm/kubeadm-certs/)
- [PKI certificates and requirements](https://kubernetes.io/docs/setup/best-practices/certificates/)
