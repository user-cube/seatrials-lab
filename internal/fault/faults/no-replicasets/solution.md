# The controller manager did not create Pods

The flag `--controllers` of `kube-controller-manager` had `-replicaset-controller` at the end. The minus sign turns a controller off. The ReplicaSets stay without Pods, and every component looks healthy.

1. Follow the chain from the Deployment to the Pods, and see where it stops:

```bash
kubectl get deployments,replicasets,pods -n tidepool
kubectl describe replicasets -n tidepool
```

2. On `open-cp1`, read the flags of the component that creates the Pods, and take the last part out:

```bash
sudo grep controllers /etc/kubernetes/manifests/kube-controller-manager.yaml
sudo sed -i 's/,-replicaset-controller$//' /etc/kubernetes/manifests/kube-controller-manager.yaml
```

3. The kubelet starts it again. The Pods come when it is the leader, in less than one minute.

Read more: [kube-controller-manager](https://kubernetes.io/docs/reference/command-line-tools-reference/kube-controller-manager/)
