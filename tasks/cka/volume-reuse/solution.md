# Get back the data of a claim that someone deleted

A volume with the policy `Retain` keeps its data when its claim goes away. It becomes `Released`, and still remembers the old claim. No other claim can use it until you remove that reference, not even one with the same name.

Run every command on `lab-cp`.

## 1. Look at the volume

```bash
kubectl get pv ledger-pv
kubectl get pv ledger-pv -o yaml
```

It is `Released`. In `spec.claimRef`, it has the `uid` of the claim that someone deleted. A new claim has another `uid`.

## 2. Remove the reference to the old claim

```bash
kubectl patch pv ledger-pv --type=json -p='[{"op":"remove","path":"/spec/claimRef"}]'
kubectl get pv ledger-pv
```

The volume is now `Available`. `kubectl edit pv ledger-pv`, and deleting all the lines of `claimRef`, does the same.

## 3. Create the claim

The class, the access mode and the size must fit the volume: `manual`, `ReadWriteOnce` and up to `2Gi`. Save this as `ledger.yaml`:

```yaml
apiVersion: v1
kind: PersistentVolumeClaim
metadata:
  name: ledger
  namespace: shop
spec:
  accessModes: [ReadWriteOnce]
  storageClassName: manual
  volumeName: ledger-pv
  resources:
    requests:
      storage: 2Gi
```

```bash
kubectl apply -f ledger.yaml
```

`volumeName` asks for this volume by its name, so the claim can not get another one.

## 4. Confirm

```bash
kubectl get pvc -n shop
kubectl get pods -n shop
kubectl exec -n shop deploy/ledger -- cat /usr/share/nginx/html/index.html
```

The Pod starts by itself, because the Deployment already waited for the claim. The last command prints `balance: 4182`.

## Read more

- [Persistent Volumes: reclaiming](https://kubernetes.io/docs/concepts/storage/persistent-volumes/#reclaiming)
- [Reserving a PersistentVolume](https://kubernetes.io/docs/concepts/storage/persistent-volumes/#reserving-a-persistentvolume)
