# Deploy an application with a Kustomize overlay

An overlay is a directory with its own `kustomization.yaml`. It takes the base as a resource and says only what is different.

Run every command on `cka-cp`.

## 1. Look at the base

```bash
kubectl kustomize /opt/shop/base
```

It has the Deployment `web`, with 1 replica of `nginx:alpine`, and the Service `web`.

## 2. Write the overlay

Create the folder, open the new file, and write the YAML below in it:

```bash
mkdir -p /opt/shop/overlays/production
vim /opt/shop/overlays/production/kustomization.yaml
```

```yaml
apiVersion: kustomize.config.k8s.io/v1beta1
kind: Kustomization
namespace: production
resources:
  - ../../base
replicas:
  - name: web
    count: 3
images:
  - name: nginx
    newTag: stable-alpine
```

The path of the base starts at the directory of the overlay. In `images`, `name` is the image in the base, without its tag.

## 3. Read the result, and apply it

```bash
kubectl kustomize /opt/shop/overlays/production
kubectl apply -k /opt/shop/overlays/production
kubectl rollout status deployment/web -n production
```

## Good to know

- `kubectl kustomize` only prints the result, and `kubectl apply -k` applies it. `kubectl diff -k` shows what would change.
- For any other field, use `patches` in the overlay.
- `namespace` sets the namespace of each object, but does not create it.
