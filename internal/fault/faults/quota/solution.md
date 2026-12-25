# The quota refused the Pods

The ResourceQuota `team-limits` limits the requests of CPU and memory. With such a quota, each new Pod must say its requests, and these Pods did not.

1. The events of the ReplicaSets have the reason:

```bash
kubectl describe replicasets -n tidepool
kubectl describe quota -n tidepool
```

2. The best answer keeps the quota, and gives requests to the Pods:

```bash
kubectl set resources deployment web client -n tidepool --requests=cpu=50m,memory=32Mi
```

A LimitRange with default requests also works, or no quota at all.

Read more: [Resource quotas](https://kubernetes.io/docs/concepts/policy/resource-quotas/)
