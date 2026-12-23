# Update an old manifest

Kubernetes removes old API versions, such as `v1beta1`, some time after the stable one exists. Objects that are already in a cluster move to the new version by themselves, but the files that you keep do not.

Run every command on `lab-cp`.

## 1. Read the errors

```bash
kubectl apply -f /opt/legacy/app.yaml
```

There are three: `no matches for kind "CronJob" in version "batch/v1beta1"`, and the same for `PodDisruptionBudget` and `Ingress`.

## 2. Find the versions of this cluster

```bash
kubectl api-resources | grep -E 'NAME|cronjobs|poddisruptionbudgets|ingresses'
```

The column `APIVERSION` says `batch/v1`, `policy/v1` and `networking.k8s.io/v1`.

## 3. Change the file

```bash
sudo vi /opt/legacy/app.yaml
```

In the CronJob and the PodDisruptionBudget, change only `apiVersion`. In the Ingress, the backend changed too. `kubectl explain` shows the new fields:

```bash
kubectl explain ingress.spec.rules.http.paths
kubectl explain ingress.spec.rules.http.paths.backend.service
```

`serviceName` and `servicePort` are now inside `service`, and `pathType` is required:

```yaml
apiVersion: networking.k8s.io/v1
kind: Ingress
metadata:
  name: web
  namespace: legacy
spec:
  rules:
    - host: legacy.example.com
      http:
        paths:
          - path: /
            pathType: Prefix
            backend:
              service:
                name: web
                port:
                  number: 80
```

## 4. Apply it

```bash
kubectl apply -f /opt/legacy/app.yaml
kubectl get cronjob,pdb,ingress -n legacy
```

The Ingress has no `ADDRESS`, because this cluster has no Ingress controller.

## Good to know

- `kubectl apply --dry-run=server -f <file>` asks the API server to check a file, and creates nothing.
- When a version still works but will go away, `kubectl` prints a warning with the version that replaces it.
- The plugin `kubectl convert` changes a file to another version. It is not part of `kubectl`, and it is not on the nodes here.
- The migration guide lists, for each release, the versions that it removes and the fields that changed.

## Read more

- [Deprecated API Migration Guide](https://kubernetes.io/docs/reference/using-api/deprecation-guide/)
- [Kubernetes Deprecation Policy](https://kubernetes.io/docs/reference/deprecation-policy/)
