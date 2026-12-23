# Show the log file of an application

The containers of a Pod do not see the files of each other. They need a volume that both mount. The sidecar then reads the file and prints it, and `kubectl logs` shows what a container prints.

Run every command on `lab-cp`.

## 1. Look at the application

```bash
kubectl logs -n shop deploy/orders
kubectl exec -n shop deploy/orders -- tail -n 3 /var/log/orders/orders.log
```

The first prints nothing. The second shows the last orders.

## 2. Add the volume and the sidecar

```bash
kubectl edit deployment orders -n shop
```

Add `initContainers` and `volumes` to the Pod, and `volumeMounts` to the container `app`. Leave its command as it is:

```yaml
spec:
  template:
    spec:
      initContainers:
        - name: logs
          image: busybox:1.37
          restartPolicy: Always
          command: ["tail", "-n", "+1", "-F", "/var/log/orders/orders.log"]
          volumeMounts:
            - name: logs
              mountPath: /var/log/orders
      containers:
        - name: app
          image: busybox:1.37
          volumeMounts:
            - name: logs
              mountPath: /var/log/orders
      volumes:
        - name: logs
          emptyDir: {}
```

`restartPolicy: Always` is what makes an init container a sidecar: Kubernetes starts it first, does not wait for it to finish, and keeps it running.

`tail -F` waits for a file that does not exist yet. This matters here, because `logs` starts before `app` creates the file. `-n +1` prints it from the first line.

## 3. Confirm

```bash
kubectl rollout status deployment/orders -n shop
kubectl get pods -n shop
kubectl logs -n shop deploy/orders -c logs -f
```

The Pod shows `2/2`, and the orders appear. Stop with `Ctrl+C`.

## Good to know

- An `emptyDir` lives as long as its Pod. A new Pod starts with an empty folder.
- A second container in `containers` would also print the file, but it has no order: it can start after `app`. In a Job, it would also stop the Job from finishing.
- When the Pod stops, the sidecars stop last, so the last lines are not lost.
- Without `-c`, `kubectl logs` shows the first container in `containers`.

## Read more

- [Sidecar Containers](https://kubernetes.io/docs/concepts/workloads/pods/sidecar-containers/)
- [Logging Architecture](https://kubernetes.io/docs/concepts/cluster-administration/logging/)
