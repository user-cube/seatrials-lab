# Give a Pod a persistent volume

A claim binds to a volume only if three things match: the class, the access modes and the size. The claim `site` gets all three wrong.

Run every command on `cka-cp`.

## 1. Compare the volume and the claim

```bash
kubectl get pv site-pv
kubectl get pvc site -n web -o yaml
kubectl describe pvc site -n web
```

| | `site-pv` | `site` |
|---|---|---|
| Class | `manual` | `fast` |
| Access modes | `ReadWriteOnce` | `ReadWriteMany` |
| Size | `1Gi` | asks for `2Gi` |

There is no StorageClass `fast` either, so nothing creates a new volume.

## 2. Create the claim again

Most of the `spec` of a claim can not change, so delete it and create it again:

```bash
kubectl delete pvc site -n web
```

Save this as `site-pvc.yaml`:

```yaml
apiVersion: v1
kind: PersistentVolumeClaim
metadata:
  name: site
  namespace: web
spec:
  accessModes: [ReadWriteOnce]
  storageClassName: manual
  resources:
    requests:
      storage: 1Gi
```

```bash
kubectl apply -f site-pvc.yaml
kubectl get pvc site -n web
```

The claim is `Bound` to `site-pv`. `volumeName: site-pv` in the `spec` would also ask for that volume by name.

## 3. Create the Pod

Save this as `site-pod.yaml`:

```yaml
apiVersion: v1
kind: Pod
metadata:
  name: site
  namespace: web
spec:
  containers:
    - name: nginx
      image: nginx:alpine
      volumeMounts:
        - name: site
          mountPath: /usr/share/nginx/html
  volumes:
    - name: site
      persistentVolumeClaim:
        claimName: site
```

```bash
kubectl apply -f site-pod.yaml
```

The volume has a `nodeAffinity` for `cka-w1`, so the scheduler puts the Pod there by itself.

## 4. Confirm

```bash
kubectl get pod site -n web -o wide
kubectl exec -n web site -- wget -qO- localhost
```

## Read more

- [Persistent Volumes](https://kubernetes.io/docs/concepts/storage/persistent-volumes/)
- [Persistent Volumes: access modes](https://kubernetes.io/docs/concepts/storage/persistent-volumes/#access-modes)
