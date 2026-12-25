# The policy let in the wrong Pods

The NetworkPolicy `web-access` accepts traffic to `web` only from Pods with the label `app=frontend`. The client has `app=client`, so its traffic was dropped.

1. The Service has endpoints, and even the address of a Pod does not answer:

```bash
kubectl get endpointslices,networkpolicies -n tidepool
kubectl get pods -n tidepool --show-labels
kubectl describe networkpolicy web-access -n tidepool
```

2. Put the label of the client in the policy, in the place of `frontend`:

```bash
kubectl edit networkpolicy web-access -n tidepool
```

Read more: [Network policies](https://kubernetes.io/docs/concepts/services-networking/network-policies/)
