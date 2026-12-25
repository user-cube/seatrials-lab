# Give a slow application time to start

The liveness probe restarts a container that does not answer. Here, it gives up after 3 failures of 5 seconds, and the application needs more than that. A startup probe solves it: while it runs, the other probes wait.

Run every command on `lab-cp`.

## 1. See the cause

```bash
kubectl get pods -n office
kubectl describe pods -n office --show-events
```

`RESTARTS` goes up, and the events say `Liveness probe failed` and `failed liveness probe, will be restarted`.

## 2. Add the startup probe

```bash
kubectl edit deployment reports -n office
```

Add `startupProbe` to the container, and leave `livenessProbe` as it is:

```yaml
spec:
  template:
    spec:
      containers:
        - name: reports
          image: busybox:1.37
          startupProbe:
            httpGet:
              path: /healthz
              port: 8080
            periodSeconds: 5
            failureThreshold: 24
```

The time is `periodSeconds` × `failureThreshold`: 5 × 24 = 120 seconds.

## 3. Confirm

```bash
kubectl rollout status deployment/reports -n office
kubectl get pods -n office
```

After about 40 seconds, the Pod shows `1/1` and `RESTARTS` is 0.

## Good to know

- The startup probe stops after its first success, and then the liveness probe starts. So a fast start does not wait for the 2 minutes.
- A large `initialDelaySeconds` in the liveness probe always waits that long, also when the application is ready before.
- A larger `failureThreshold` in the liveness probe would help the start, but then a real failure also takes longer to find.
- If the startup probe never succeeds, Kubernetes restarts the container.
- A readiness probe never restarts a container. It only decides if the Services send traffic to the Pod.

## Read more

- [Configure Liveness, Readiness and Startup Probes](https://kubernetes.io/docs/tasks/configure-pod-container/configure-liveness-readiness-startup-probes/)
