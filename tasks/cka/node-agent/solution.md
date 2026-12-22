# Run an agent on every node

A DaemonSet runs one Pod on each node, and adds one when a node joins. It has no `replicas`.

Run every command on `cka-cp`.

## 1. Look at the nodes

```bash
kubectl describe nodes | grep -E '^Name:|^Taints:'
```

`cka-cp` has the taint `node-role.kubernetes.io/control-plane:NoSchedule`. Without a toleration, the DaemonSet skips it.

## 2. Create the PriorityClass

```bash
kubectl create priorityclass node-agent --value=100000
```

## 3. Create the DaemonSet

There is no `kubectl create daemonset`. Save this as `agent.yaml`:

```yaml
apiVersion: apps/v1
kind: DaemonSet
metadata:
  name: agent
  namespace: monitoring
spec:
  selector:
    matchLabels:
      app: agent
  template:
    metadata:
      labels:
        app: agent
    spec:
      priorityClassName: node-agent
      tolerations:
        - key: node-role.kubernetes.io/control-plane
          operator: Exists
          effect: NoSchedule
      initContainers:
        - name: page
          image: busybox:1.37
          command: ["sh", "-c", "echo 'agent ready' > /work/index.html"]
          volumeMounts:
            - name: page
              mountPath: /work
      containers:
        - name: agent
          image: nginx:alpine
          ports:
            - containerPort: 80
          volumeMounts:
            - name: page
              mountPath: /usr/share/nginx/html
      volumes:
        - name: page
          emptyDir: {}
```

```bash
kubectl apply -f agent.yaml
```

The init container writes the page in the volume `page`, and stops. Only then does `nginx` start, with the same volume in the folder that it serves.

## 4. Check the result

```bash
kubectl rollout status daemonset/agent -n monitoring
kubectl get pods -n monitoring -o wide
```

There is one Pod on `cka-cp` and one on `cka-w1`. Read the page of each Pod:

```bash
for ip in $(kubectl get pods -n monitoring -o jsonpath='{.items[*].status.podIP}'); do curl "http://$ip/"; done
```

It prints `agent ready` two times.

## Good to know

- To write less, start from `kubectl create deployment agent -n monitoring --image=nginx:alpine --dry-run=client -o yaml`. Change `kind` to `DaemonSet`, and remove `replicas`, `strategy` and `status`.
- A Pod with a higher priority can make the scheduler remove Pods with a lower one, when a node has no space.
- `Init:0/1` in `kubectl get pods` means that the init container has not finished. Read it with `kubectl logs <pod> -c page`.
- An init container with `restartPolicy: Always` is a sidecar: it keeps running next to the main container.

## Read more

- [DaemonSet](https://kubernetes.io/docs/concepts/workloads/controllers/daemonset/)
- [Init containers](https://kubernetes.io/docs/concepts/workloads/pods/init-containers/)
- [Pod priority and preemption](https://kubernetes.io/docs/concepts/scheduling-eviction/pod-priority-preemption/)
