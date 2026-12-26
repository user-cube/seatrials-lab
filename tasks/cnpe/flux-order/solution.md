# Deploy two folders in the right order with Flux

A GitRepository says where the files are. A Kustomization applies one folder of it, and can wait for another Kustomization.

Run every command on `lab-cp`.

## 1. Create the three objects

```bash
kubectl apply -f - <<'EOF'
apiVersion: source.toolkit.fluxcd.io/v1
kind: GitRepository
metadata:
  name: fleet
  namespace: flux-system
spec:
  interval: 30s
  url: http://git.platform/fleet.git
  ref:
    branch: main
---
apiVersion: kustomize.toolkit.fluxcd.io/v1
kind: Kustomization
metadata:
  name: infrastructure
  namespace: flux-system
spec:
  interval: 1m
  retryInterval: 15s
  path: ./infrastructure
  prune: true
  wait: true
  sourceRef:
    kind: GitRepository
    name: fleet
---
apiVersion: kustomize.toolkit.fluxcd.io/v1
kind: Kustomization
metadata:
  name: apps
  namespace: flux-system
spec:
  interval: 1m
  retryInterval: 15s
  path: ./apps
  prune: true
  wait: true
  dependsOn:
    - name: infrastructure
  sourceRef:
    kind: GitRepository
    name: fleet
EOF
```

- `dependsOn` waits until the other Kustomization is `Ready`
- `wait: true` makes it `Ready` only when all of its objects are ready, such as the CustomResourceDefinition. Without it, it is enough to send them to the cluster
- `prune: true` deletes what is no longer in Git

This Kustomization is an object of Flux. It is not the file `kustomization.yaml`, which the folder can also have.

## 2. See the order

```bash
kubectl wait kustomization.kustomize.toolkit.fluxcd.io --all -n flux-system --for=condition=Ready --timeout=180s
flux get kustomizations
kubectl get pages,deployments,configmaps -n shop
```

## 3. Take the ConfigMap out of Git

```bash
git clone http://git.platform/fleet.git
cd fleet
git rm apps/old.yaml
git commit -m 'Delete the ConfigMap old'
git push
cd ..
flux reconcile kustomization apps --with-source
kubectl get configmaps -n shop
```

`flux reconcile` asks Flux to look now. Without it, Flux does the same in less than 2 minutes.

## Good to know

- `flux create source git` and `flux create kustomization` write the same objects. With `--export`, they only print the YAML.
- `flux get all` shows everything, and `flux logs --level=error` shows only the errors.
- `flux suspend kustomization apps` stops it, for example during an incident. `flux resume` starts it again.
- A HelmRelease is the same idea for a Helm chart, and also has `dependsOn`.

## Read more

- [Flux: Kustomization](https://fluxcd.io/flux/components/kustomize/kustomizations/)
- [Flux: Git Repositories](https://fluxcd.io/flux/components/source/gitrepositories/)
