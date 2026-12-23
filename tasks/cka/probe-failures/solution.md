# Repair the health checks of an application

nginx works, but both probes of `web` are wrong. The readiness probe asks for a page that does not exist, so the Pods are never ready. The liveness probe checks a port where nothing listens, so the kubelet restarts the container again and again.

Run every command on `lab-cp`.

## 1. Look at the Service and the Pods

```bash
kubectl get endpointslices -n shop -l kubernetes.io/service-name=web
kubectl get pods -n shop -l app=web
```

The selector of the Service matches the Pods, but the endpoints are not ready. A Service sends traffic only to Pods that are ready, and the Pods show `0/1` and a growing number of restarts.

## 2. Read the events

```bash
kubectl describe pod -n shop -l app=web --show-events
```

With more than one Pod, `kubectl describe` hides the events, unless you add `--show-events`. They say:

```
Readiness probe failed: HTTP probe failed with statuscode: 404
Liveness probe failed: dial tcp 10.0.1.5:8080: connect: connection refused
Container web failed liveness probe, will be restarted
```

The probes are under `readinessProbe` and `livenessProbe` in the Deployment:

```bash
kubectl get deployment web -n shop -o yaml
```

nginx answers on port `80`, at `/`. `/healthz` gives `404`, and nothing listens on `8080`.

## 3. Correct the probes

```bash
kubectl edit deployment web -n shop
```

Change two values, and leave the rest as it is: the `path` of `readinessProbe` from `/healthz` to `/`, and the `port` of `livenessProbe` from `8080` to `80`:

```yaml
readinessProbe:
  httpGet:
    path: /
    port: 80
livenessProbe:
  tcpSocket:
    port: 80
```

```bash
kubectl rollout status deployment/web -n shop
kubectl exec -n shop deploy/client -- wget -qO- -T 2 web
```

## Good to know

| Probe | When it fails |
|---|---|
| `readinessProbe` | The Pod stays running, but the Services send it no traffic |
| `livenessProbe` | The kubelet restarts the container |
| `startupProbe` | The other probes wait until it passes, for applications that start slowly |
