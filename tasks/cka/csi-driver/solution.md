# Install a storage driver and use it

Kubernetes does not know NFS servers, clouds or disk arrays. A CSI driver does, and the cluster talks to it through a common interface. The driver has a Pod on each node, to mount the volumes there, and a controller that creates them.

Run every command on `lab-cp`.

## 1. Look at the problem

```bash
kubectl get pods -n web
kubectl describe pods -n web --show-events
kubectl get csidrivers
```

The Pods are `Pending`, because the claim `reports` does not exist. There is no driver for NFS in the list.

## 2. Install the driver

```bash
helm repo add csi-driver-nfs https://raw.githubusercontent.com/kubernetes-csi/csi-driver-nfs/master/charts
helm install csi-driver-nfs csi-driver-nfs/csi-driver-nfs --version 4.13.6 --namespace kube-system
```

Wait until its Pods run, and look at the driver:

```bash
kubectl get pods -n kube-system -l app.kubernetes.io/instance=csi-driver-nfs
kubectl get csidrivers
kubectl get csinodes
```

`csinodes` shows one driver on each node.

## 3. Create the class and the claim

The class has the name of the driver as its `provisioner`. Save this as `shared.yaml`:

```yaml
apiVersion: storage.k8s.io/v1
kind: StorageClass
metadata:
  name: shared
provisioner: nfs.csi.k8s.io
parameters:
  server: 10.110.0.11
  share: /srv/nfs
---
apiVersion: v1
kind: PersistentVolumeClaim
metadata:
  name: reports
  namespace: web
spec:
  accessModes: [ReadWriteMany]
  storageClassName: shared
  resources:
    requests:
      storage: 1Gi
```

```bash
kubectl apply -f shared.yaml
```

The Pods run on two nodes and both write, so the mode is `ReadWriteMany`. `ReadWriteOnce` is for one node only.

## 4. Confirm

```bash
kubectl get pvc -n web
kubectl get pods -n web -o wide
```

The claim is `Bound` to a volume that the driver created, and there is one Pod `Running` on each node.

If the claim stays `Pending`, its events say why:

```bash
kubectl describe pvc reports -n web
```

## Read more

- [Persistent Volumes: CSI](https://kubernetes.io/docs/concepts/storage/volumes/#csi)
- [Storage Classes](https://kubernetes.io/docs/concepts/storage/storage-classes/)
