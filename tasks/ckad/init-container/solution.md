# Write a page before the web server starts

An init container runs before the others, and they only start after it finishes without an error. Here, it writes the page in a volume, and `nginx` mounts the same volume.

Run every command on `lab-cp`.

## 1. Change the Deployment

```bash
kubectl edit deployment site -n web
```

Add `initContainers` and `volumes` to the Pod, and `volumeMounts` to the container `nginx`:

```yaml
spec:
  template:
    spec:
      initContainers:
        - name: page
          image: busybox:1.37
          command: ["sh", "-c", "echo $POD_NAME > /page/index.html"]
          env:
            - name: POD_NAME
              valueFrom:
                fieldRef:
                  fieldPath: metadata.name
          volumeMounts:
            - name: page
              mountPath: /page
      containers:
        - name: nginx
          image: nginx:alpine
          volumeMounts:
            - name: page
              mountPath: /usr/share/nginx/html
      volumes:
        - name: page
          emptyDir: {}
```

`fieldRef` gives the container information about its own Pod. This is the downward API. The command needs `sh -c`, because `>` only works in a shell.

## 2. Confirm

```bash
kubectl rollout status deployment/site -n web
kubectl get pods -n web -o wide
for ip in $(kubectl get pods -n web -l app=site -o jsonpath='{.items[*].status.podIP}'); do curl -s "$ip"; done
```

The loop prints the names of the 2 Pods. If a Pod shows `Init:Error` or `Init:CrashLoopBackOff`, read the logs of its init container:

```bash
kubectl logs -n web deploy/site -c page
```

## Good to know

- The two containers can mount the volume in different folders. Only the volume has to be the same.
- The host name of a Pod is its name, so `hostname > /page/index.html` works too.
- With more than one init container, they run one by one, in the order of the file.
- An init container often waits for something: `until nslookup db; do sleep 2; done`.
- `fieldRef` can also give `metadata.namespace`, `spec.nodeName` and `status.podIP`.

## Read more

- [Init Containers](https://kubernetes.io/docs/concepts/workloads/pods/init-containers/)
- [Downward API](https://kubernetes.io/docs/concepts/workloads/pods/downward-api/)
