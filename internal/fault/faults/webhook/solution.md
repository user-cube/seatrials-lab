# A webhook refused each new Pod

The ValidatingWebhookConfiguration `tidepool-policy` sends each new Pod to the Service `policy-server`, in the namespace `policy`. That Service does not exist, and with `failurePolicy: Fail` the API server then refuses the Pod.

1. The events of the ReplicaSets name the webhook:

```bash
kubectl describe replicasets -n tidepool
kubectl get validatingwebhookconfigurations
kubectl describe validatingwebhookconfiguration tidepool-policy
```

2. Nothing answers for this webhook, so delete its configuration:

```bash
kubectl delete validatingwebhookconfiguration tidepool-policy
```

3. The ReplicaSets try again after some time. To make it faster:

```bash
kubectl rollout restart deployment -n tidepool
```

Read more: [Dynamic admission control](https://kubernetes.io/docs/reference/access-authn-authz/extensible-admission-controllers/)
