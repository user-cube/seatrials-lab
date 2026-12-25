# The scheduler did not run

The manifest of `kube-scheduler` had an image that does not exist, with `-1` at the end of its tag. Without the scheduler, no new Pod gets a node.

1. A `Pending` Pod without events means that nobody looked at it:

```bash
kubectl describe pods -n tidepool --show-events
kubectl get pods -n kube-system
kubectl describe pod kube-scheduler-open-cp1 -n kube-system
```

2. On `open-cp1`, compare the image with the one of the API server, and correct the tag:

```bash
sudo grep image: /etc/kubernetes/manifests/*.yaml
sudo sed -i 's#\(kube-scheduler:v[0-9.]*\)-1$#\1#' /etc/kubernetes/manifests/kube-scheduler.yaml
```

3. The kubelet starts the scheduler again, and the Pods get a node:

```bash
kubectl get pods -n tidepool -o wide
```

Read more: [Create static Pods](https://kubernetes.io/docs/tasks/configure-pod-container/static-pod/)
