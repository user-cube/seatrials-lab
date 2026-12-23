# Make an application fit in its quota

A ResourceQuota limits what all the Pods of a namespace use together. When it counts requests and limits, every Pod must have them. Otherwise the cluster refuses the Pod.

Run every command on `lab-cp`.

## 1. Find the cause

```bash
kubectl get deployment,replicaset,pods -n team-a
kubectl describe replicaset -n team-a
```

There are no Pods to look at, so the reason is in the events of the ReplicaSet:

```
Error creating: pods "api-..." is forbidden: failed quota: team-a: must specify limits.cpu for: nginx; ...
```

## 2. Read the quota

```bash
kubectl describe resourcequota team-a -n team-a
```

| | Quota | Each of the 3 Pods |
|---|---|---|
| `requests.cpu` | 300m | 100m |
| `requests.memory` | 384Mi | 128Mi |
| `limits.cpu` | 600m | 200m |
| `limits.memory` | 768Mi | 256Mi |

## 3. Give the container its part

```bash
kubectl set resources deployment api -n team-a --requests=cpu=100m,memory=128Mi --limits=cpu=200m,memory=256Mi
```

## 4. Confirm

```bash
kubectl rollout status deployment/api -n team-a
kubectl describe resourcequota team-a -n team-a
```

There are 3 Pods, and `Used` is the same as `Hard`.

## If the update stops

When the quota is all in use, a new update can not start one more Pod before it stops an old one. If you set wrong values first, and then correct them, delete the old Pods:

```bash
kubectl scale deployment api -n team-a --replicas=0
kubectl scale deployment api -n team-a --replicas=3
```

For an application that always fills its quota, use `maxSurge: 0` and `maxUnavailable: 1`.

## Good to know

- `100m` is 100 thousandths of a CPU. `128Mi` counts in steps of 1024, and `128M` in steps of 1000.
- The scheduler uses the requests to choose a node. The limits work when the container runs: too much CPU makes it slower, and too much memory stops it with `OOMKilled`.
- A LimitRange gives values to the containers that have none, and can set a minimum and a maximum for each one.
- A quota can also count objects, such as `pods: 10` or `count/deployments.apps: 5`.

## Read more

- [Resource Quotas](https://kubernetes.io/docs/concepts/policy/resource-quotas/)
- [Resource Management for Pods and Containers](https://kubernetes.io/docs/concepts/configuration/manage-resources-containers/)
