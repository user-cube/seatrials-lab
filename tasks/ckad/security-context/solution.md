# Limit what a container can do

`securityContext` sets the rights of a container. With fewer rights, a fault in the application does less harm.

Run every command on `lab-cp`.

## 1. See what it can do now

```bash
kubectl exec -n secure deploy/clock -- id
kubectl get deployment clock -n secure -o yaml
```

It runs as `root`, and the Deployment has no `securityContext` for the container.

## 2. Change the Deployment

```bash
kubectl edit deployment clock -n secure
```

Add `securityContext` and `volumeMounts` to the container, and `volumes` to the Pod. Leave the other fields as they are:

```yaml
spec:
  template:
    spec:
      containers:
        - name: clock
          image: busybox:1.37
          securityContext:
            runAsUser: 1000
            allowPrivilegeEscalation: false
            readOnlyRootFilesystem: true
            capabilities:
              drop: ["ALL"]
          volumeMounts:
            - name: tmp
              mountPath: /tmp
      volumes:
        - name: tmp
          emptyDir: {}
```

With a read-only root filesystem, the application can only write in its volumes. Without the `emptyDir`, the container stops with `can't create /tmp/time: Read-only file system`.

## 3. Confirm

```bash
kubectl rollout status deployment/clock -n secure
kubectl exec -n secure deploy/clock -- id -u
kubectl exec -n secure deploy/clock -- cat /tmp/time
kubectl exec -n secure deploy/clock -- touch /test
```

The first two after the rollout print `1000` and the time. The last one must fail, with `Read-only file system`.

## Good to know

- `runAsUser` can also be in the `securityContext` of the Pod, for all its containers. `capabilities`, `allowPrivilegeEscalation` and `readOnlyRootFilesystem` exist only for a container.
- `kubectl explain pod.spec.containers.securityContext` lists the fields.
- `runAsNonRoot: true` chooses no user. It only refuses to start a container that would run as `root`.
- `fsGroup`, in the Pod, gives a group to the files of its volumes. An `emptyDir` does not need it, because everyone can write there.
- If an application needs one capability, drop all and add it: `add: ["NET_BIND_SERVICE"]`.

## Read more

- [Configure a Security Context](https://kubernetes.io/docs/tasks/configure-pod-container/security-context/)
- [Pod Security Standards](https://kubernetes.io/docs/concepts/security/pod-security-standards/)
