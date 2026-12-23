# Roll back a broken update

The update asked for an image that does not exist. The new Pod can not start, so the rollout stops, and the old Pods keep running.

Run every command on `lab-cp`.

## 1. Look at the rollout

```bash
kubectl rollout status deployment/web -n shop --timeout=5s
kubectl get pods -n shop
kubectl rollout history deployment/web -n shop
```

The first command ends with `timed out waiting for the condition`. Without `--timeout`, it waits forever, and you leave it with Ctrl+C.

One Pod is in `ImagePullBackOff`. The history has two revisions: the update is revision 2.

```bash
kubectl rollout history deployment/web -n shop --revision=1
```

Revision 1 uses `nginx:stable-alpine`.

## 2. Roll back

```bash
kubectl rollout undo deployment/web -n shop
kubectl rollout status deployment/web -n shop
```

`undo` goes back one revision. `--to-revision=1` does the same here. The rollback becomes a new revision, 3.

## 3. Change the strategy

```bash
kubectl edit deployment web -n shop
```

```yaml
spec:
  strategy:
    type: RollingUpdate
    rollingUpdate:
      maxUnavailable: 0
      maxSurge: 1
```

With `maxUnavailable: 0`, an update removes an old Pod only when a new one is ready. `maxSurge: 1` lets it create one extra Pod at a time. A change to the strategy does not create a new revision: only changes to the Pod template do.

## 4. Confirm

```bash
kubectl get deployment web -n shop
kubectl get deployment web -n shop -o jsonpath='{.spec.template.spec.containers[0].image}'
```

## Read more

- [Deployments: rolling back](https://kubernetes.io/docs/concepts/workloads/controllers/deployment/#rolling-back-a-deployment)
