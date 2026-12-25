# Repair a node that evicts its Pods

The kubelet of `lab-w1` must keep 90% of the memory free. The node always uses more than the other 10%, so the kubelet thinks that it has no memory left, evicts the Pods and refuses new ones.

## 1. Look at the Pods

On `lab-cp`:

```bash
kubectl get pods -n shop
kubectl get events -n shop --sort-by=.lastTimestamp | tail
```

Some Pods are `Completed`, and their events say `Evicted`, because `The node had condition: [MemoryPressure]`. The others are `Pending`, because the node has the taint `node.kubernetes.io/memory-pressure`.

## 2. Look at the node

```bash
kubectl describe node lab-w1
```

`MemoryPressure` is `True`. Is it so? On `lab-w1`:

```bash
free -h
```

A lot of memory is available. So the limit is wrong, and not the use.

## 3. Look at the limit

The kubelet has its limits in its configuration. On `lab-w1`:

```bash
sudo grep -A5 evictionHard /var/lib/kubelet/config.yaml
```

`memory.available: 90%` tells the kubelet to evict Pods when less than 90% of the memory is free.

## 4. Correct it

Open the file and change the line to `memory.available: 100Mi`, which is the default:

```bash
sudo vim /var/lib/kubelet/config.yaml
```

```yaml
evictionHard:
  imagefs.available: 15%
  memory.available: 100Mi
  nodefs.available: 10%
  nodefs.inodesFree: 5%
```

```bash
sudo systemctl restart kubelet
```

You can also delete the whole block `evictionHard`, and the kubelet uses the defaults. Do not delete only the line of the memory: a limit that is missing from the block counts as `0`, and the node loses its protection.

## 5. Confirm

On `lab-cp`:

```bash
kubectl describe node lab-w1 | grep MemoryPressure
kubectl get pods -n shop
```

Two Pods are `Running`. The ones that the node evicted stay in the list, and you can delete them:

```bash
kubectl delete pods -n shop --field-selector=status.phase=Succeeded
```

## Read more

- [Node-pressure eviction](https://kubernetes.io/docs/concepts/scheduling-eviction/node-pressure-eviction/)
- [Kubelet configuration](https://kubernetes.io/docs/reference/config-api/kubelet-config.v1beta1/)
