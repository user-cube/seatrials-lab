# Give an application more Pods

The Deployment `web` has `replicas: 1`, so Kubernetes keeps only one Pod.

Run every command on `lab-cp`.

## 1. Look at the Deployment

```bash
kubectl get deployment web -n shop
```

`READY` shows `1/1`: it asks for one Pod, and has it.

## 2. Ask for 3 Pods

```bash
kubectl scale deployment web -n shop --replicas=3
```

```bash
kubectl get pods -n shop
```

After a few seconds, there are 3 Pods with the status `Running`.
