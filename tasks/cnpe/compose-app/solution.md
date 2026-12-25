# Give the teams an application with one object

The type says what a team can ask. The Composition says what the platform creates for it, in a pipeline of functions.

Run every command on `lab-cp`.

## 1. See what exists

```bash
kubectl get functions
kubectl get compositeresourcedefinition webapps.platform.example.com -o yaml
```

## 2. Create the Composition

```bash
kubectl apply -f - <<'EOF'
apiVersion: apiextensions.crossplane.io/v1
kind: Composition
metadata:
  name: webapps
spec:
  compositeTypeRef:
    apiVersion: platform.example.com/v1
    kind: WebApp
  mode: Pipeline
  pipeline:
    - step: resources
      functionRef:
        name: patch-and-transform
      input:
        apiVersion: pt.fn.crossplane.io/v1beta1
        kind: Resources
        resources:
          - name: deployment
            base:
              apiVersion: apps/v1
              kind: Deployment
              spec:
                template:
                  spec:
                    containers:
                      - name: web
                        ports:
                          - containerPort: 80
            patches:
              - fromFieldPath: metadata.name
                toFieldPath: metadata.name
              - fromFieldPath: metadata.name
                toFieldPath: spec.selector.matchLabels.app
              - fromFieldPath: metadata.name
                toFieldPath: spec.template.metadata.labels.app
              - fromFieldPath: spec.image
                toFieldPath: spec.template.spec.containers[0].image
              - fromFieldPath: spec.size
                toFieldPath: spec.replicas
                transforms:
                  - type: map
                    map:
                      small: 1
                      large: 3
          - name: service
            base:
              apiVersion: v1
              kind: Service
              spec:
                ports:
                  - port: 80
            patches:
              - fromFieldPath: metadata.name
                toFieldPath: metadata.name
              - fromFieldPath: metadata.name
                toFieldPath: spec.selector.app
              - type: ToCompositeFieldPath
                fromFieldPath: spec.clusterIP
                toFieldPath: status.address
    - step: ready
      functionRef:
        name: auto-ready
EOF
```

- `base` is the resource, and `patches` copy values into it. A patch goes from the WebApp to the resource, except `ToCompositeFieldPath`, which goes back
- The transform `map` changes `small` into 1 and `large` into 3
- The labels use the name of the WebApp, so each Service finds only its own Pods
- Without the step `ready`, the WebApp waits for a condition `Ready` that a Deployment does not have

## 3. Create the two applications

```bash
kubectl apply -f - <<'EOF'
apiVersion: platform.example.com/v1
kind: WebApp
metadata:
  name: cart
  namespace: shop
spec:
  image: nginx:alpine
---
apiVersion: platform.example.com/v1
kind: WebApp
metadata:
  name: catalog
  namespace: shop
spec:
  image: nginx:alpine
  size: large
EOF
kubectl wait webapp --all -n shop --for=condition=Ready --timeout=180s
kubectl get webapps,deployments,services -n shop
```

## 4. Confirm

```bash
curl -s -o /dev/null -w '%{http_code}\n' http://$(kubectl get webapp catalog -n shop -o jsonpath='{.status.address}')
```

The answer is `200`.

## Good to know

- When a WebApp is not `Synced`, `kubectl describe webapp cart -n shop` shows the error in its events.
- Crossplane reconciles all the time. If you delete the Deployment, it comes back. If you delete the WebApp, everything goes away.
- Here, the resources are of Kubernetes. With a provider, `base` can also be a bucket or a database in a cloud.
- For a kind that Crossplane does not know, give it the permission: a ClusterRole with the label `rbac.crossplane.io/aggregate-to-crossplane: "true"`.
- In Crossplane 2, a composite resource is in a namespace, and there are no claims.

## Read more

- [Crossplane: Compositions](https://docs.crossplane.io/latest/composition/compositions/)
- [Crossplane: Patch and Transform](https://docs.crossplane.io/latest/guides/function-patch-and-transform/)
