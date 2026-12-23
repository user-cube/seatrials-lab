# Install an operator and use its custom resource

A CustomResourceDefinition (CRD) adds a type to the API. An operator is a controller, in a normal Deployment, that does the work for the objects of that type.

Run every command on `lab-cp`.

## 1. Look at the manifests

```bash
ls /opt/website-operator
grep -A 2 WATCH_NAMESPACE /opt/website-operator/operator.yaml
```

`crds.yaml` has the type, and `operator.yaml` has the Deployment and its permissions. The operator watches `default`, not `sites`.

## 2. Install the operator

```bash
kubectl apply -f /opt/website-operator/
kubectl set env deployment/website-operator -n website-operator WATCH_NAMESPACE=sites
kubectl rollout status deployment/website-operator -n website-operator
```

You can also change the value in `operator.yaml` with `sudo` before you apply it.

## 3. Find the fields of the new type

```bash
kubectl api-resources --api-group=web.example.com
kubectl explain website.spec --recursive
```

The first command gives the `apiVersion`, `web.example.com/v1alpha1`. The second gives the fields: `replicas`, and `title` inside `page`. If it says `couldn't find resource`, wait some seconds: the cluster has just learned the type.

## 4. Create the Website

Save this as `website.yaml`:

```yaml
apiVersion: web.example.com/v1alpha1
kind: Website
metadata:
  name: docs
  namespace: sites
spec:
  replicas: 3
  page:
    title: Team documentation
```

```bash
kubectl apply -f website.yaml
```

## 5. Check the result

```bash
kubectl get websites,deployments,services -n sites
```

After some seconds, the Website shows 3 under `READY`.

## Good to know

- Without its operator, a custom resource is only data in the API: nothing happens.
- When nothing happens, read the logs of the operator: `kubectl logs -n website-operator deploy/website-operator`.
- The error `no matches for kind "Website"` means that the CRD is not installed, or that the `apiVersion` is wrong.
- When you delete a CRD, the cluster also deletes all the objects of its type.

## Read more

- [Custom Resources](https://kubernetes.io/docs/concepts/extend-kubernetes/api-extension/custom-resources/)
- [Operator pattern](https://kubernetes.io/docs/concepts/extend-kubernetes/operator/)
