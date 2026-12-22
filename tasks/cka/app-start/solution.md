# Repair applications that do not start

Each Deployment has its own fault: `api` reads a key that its ConfigMap does not have, and `worker` needs more memory than its limit.

Run every command on `cka-cp`.

## 1. Look at the Pods

```bash
kubectl get pods -n shop
```

The Pods of `api` are `CreateContainerConfigError`: the container is never created. The Pod of `worker` is `CrashLoopBackOff`: it starts, stops, and starts again.

## 2. Repair api

```bash
kubectl describe pod -n shop -l app=api --show-events
```

With more than one Pod, `kubectl describe` hides the events, unless you add `--show-events`.

The events say `couldn't find key db_host in ConfigMap shop/api`. Look at the ConfigMap:

```bash
kubectl get configmap api -n shop -o yaml
```

It has `database_host`, and the Deployment asks for `db_host`. You can not change the Deployment, so add the key to the ConfigMap:

```bash
kubectl patch configmap api -n shop --type=merge -p '{"data":{"db_host":"db.shop.svc"}}'
```

The kubelet tries again by itself, so the Pods start in a few seconds. Check the value:

```bash
kubectl exec -n shop deploy/api -- printenv DB_HOST
```

## 3. Repair worker

```bash
kubectl describe pod -n shop -l app=worker
kubectl logs -n shop deploy/worker --previous
```

`Last State` says `Terminated`, with `Reason: OOMKilled` and `Exit Code: 137`: the container used more memory than its limit of `32Mi`, so the kernel stopped it. The logs of the last run end with `loading the cache`: it needs a buffer of 64 MiB.

Raise the limit, and keep it at `128Mi` or less:

```bash
kubectl set resources deployment worker -n shop --requests=memory=128Mi --limits=memory=128Mi
kubectl rollout status deployment/worker -n shop
```

## Good to know

| Status | Where to look |
|---|---|
| `CreateContainerConfigError` | The events of the Pod: a missing ConfigMap, Secret or key |
| `ImagePullBackOff` | The events of the Pod: the name of the image, or the registry |
| `CrashLoopBackOff` | `kubectl logs --previous`, and `Last State` in `kubectl describe pod` |
| `OOMKilled`, exit code `137` | The memory limit of the container |
