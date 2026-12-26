# Install Istio with Helm

Istio has a chart for each part. `base` has the new types of the API, such as VirtualService, and `istiod` is the control plane. `base` goes first, because `istiod` needs those types.

Run every command on `lab-cp`.

## 1. Add the repository

```bash
helm repo add istio https://blob.istio.io/istio-release/charts
helm repo update
helm search repo istio/istiod --versions | head
```

## 2. Install the two charts

```bash
helm install istio-base istio/base -n istio-system --create-namespace --version 1.31.6 --set defaultRevision=default
helm install istiod istio/istiod -n istio-system --version 1.31.6 -f /opt/istiod-values.yaml --wait
```

- `--version` is the version of the chart, and it is the same as the one of Istio. Without it, Helm takes the newest one
- `--wait` returns only when `istiod` is ready
- `defaultRevision` says which `istiod` checks the objects of Istio that you create

## 3. Put the application in the mesh

The label asks for the proxy, but only for new Pods. Restart the ones that exist.

```bash
kubectl label namespace shop istio-injection=enabled
kubectl rollout restart deployment -n shop
kubectl rollout status deployment/web -n shop
kubectl rollout status deployment/api -n shop
```

## 4. Confirm

```bash
helm list -n istio-system
kubectl get pods -n shop
```

The Pods show `2/2`: the application, and the proxy. The old Pods can take some seconds to go.

## Good to know

- With `istioctl`, one command does the same: `istioctl install --set profile=minimal`. Do not mix the two ways in one installation.
- An ingress gateway is another chart, `istio/gateway`. For the ambient mode you also need `istio/cni` and `istio/ztunnel`.
- `helm show values istio/istiod` lists all the values. The settings of the mesh are under `meshConfig`.
- To upgrade in place, use `helm upgrade` with the new version: first `istio-base`, then `istiod`. Then restart the Pods, to give them the new proxy.

## Read more

- [Istio: Install with Helm](https://istio.io/latest/docs/setup/install/helm/)
- [Istio: Installing the Sidecar](https://istio.io/latest/docs/setup/additional-setup/sidecar-injection/)
