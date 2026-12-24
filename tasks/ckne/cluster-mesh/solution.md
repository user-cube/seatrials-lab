# Use a Service of another cluster

With Cluster Mesh, the Cilium of each cluster reads the Services and the Pods of the other. When a Service has the same name and namespace in both, and is global, Cilium puts together the Pods of the two clusters.

Run every command on `lab-cp`.

## 1. See how it is now

```bash
kubectl get pods,services -n shop --context one
kubectl get pods,services -n shop --context two
kubectl exec -n shop deploy/client --context one -- curl -s -m 3 http://web
```

There is no answer, because the Service in `one` has no Pods.

## 2. Connect the clusters

```bash
cilium clustermesh connect --context one --destination-context two
cilium clustermesh status --context one --wait
```

The connection is for both directions, so one command is enough. It can take a minute.

## 3. Make the Service global

```bash
kubectl annotate service web -n shop service.cilium.io/global=true --context one
kubectl annotate service web -n shop service.cilium.io/global=true --context two
```

The annotation in `two` shares its Pods. The one in `one` accepts the Pods of the others.

## 4. Confirm

```bash
sleep 5
kubectl exec -n shop deploy/client --context one -- curl -s http://web
```

It shows `web of the cluster two`.

## Good to know

- Each cluster needs its own name, its own `cluster.id`, and different ranges for the Pods. The nodes must reach each other.
- The clusters must trust the same authority. Here they share the Secret `cilium-ca`.
- With Pods in both clusters, the traffic goes to all of them. The annotation `service.cilium.io/affinity: local` prefers the ones of the same cluster, and uses the others when these stop.
- `service.cilium.io/shared: "false"` in a cluster keeps its Pods only for itself.
- The Multi-Cluster Services API is the standard of Kubernetes for this, with a ServiceExport in a cluster and a ServiceImport in the others. The name ends with `svc.clusterset.local`.

## Read more

- [Cilium: Cluster Mesh](https://docs.cilium.io/en/stable/network/clustermesh/)
- [Multi-Cluster Services API](https://multicluster.sigs.k8s.io/concepts/multicluster-services-api/)
