# Create the default StorageClass

A StorageClass says which provisioner creates the volumes, and how. The default class is only an annotation, so the new class needs it, and the old one must lose it.

Run every command on `lab-cp`.

## 1. Look at the classes

```bash
kubectl get storageclass
```

`local-path` is the default one. Its YAML is a good start for the new class:

```bash
kubectl get storageclass local-path -o yaml
```

## 2. Create the class

Save this as `class.yaml`:

```yaml
apiVersion: storage.k8s.io/v1
kind: StorageClass
metadata:
  name: local-keep
  annotations:
    storageclass.kubernetes.io/is-default-class: "true"
provisioner: rancher.io/local-path
reclaimPolicy: Retain
volumeBindingMode: WaitForFirstConsumer
```

```bash
kubectl apply -f class.yaml
```

- `reclaimPolicy: Retain` keeps the volume and its data when the claim is deleted. Without this line, it is `Delete`.
- `volumeBindingMode: WaitForFirstConsumer` waits for a Pod. Without this line, it is `Immediate`.

## 3. Remove the old default

```bash
kubectl annotate storageclass local-path storageclass.kubernetes.io/is-default-class=false --overwrite
```

## 4. Check the result

```bash
kubectl get storageclass
```

Only `local-keep` has `(default)` next to its name.

## Good to know

- With two default classes, a claim without a class gets the newest one. It works, but it is easy to get wrong.
- The value of the annotation is text, so it needs the quotes in YAML: `"true"`.
- You can not change `provisioner`, `reclaimPolicy` or `volumeBindingMode` of a class. To correct them, delete the class and create it again. The volumes it already made stay as they are.
- A claim with `storageClassName: ""` asks for no class at all, and does not get the default one.

## Read more

- [Storage Classes](https://kubernetes.io/docs/concepts/storage/storage-classes/)
- [Change the default StorageClass](https://kubernetes.io/docs/tasks/administer-cluster/change-default-storage-class/)
