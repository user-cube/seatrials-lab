# Repair an operator that does nothing

An operator is a normal Pod. Start with its logs: a Pod that is `Running` can still fail in everything it tries.

Run every command on `lab-cp`.

## 1. Read the logs

```bash
kubectl get websites -n shop
kubectl logs -n operators deployment/website-operator --tail=5
```

The operator looks in the namespace `shops`, which does not exist. The API says `forbidden`, because it has no permission there.

## 2. Correct the namespace

```bash
kubectl set env deployment/website-operator -n operators WATCH_NAMESPACE=shop
kubectl rollout status deployment/website-operator -n operators --timeout=120s
sleep 5
kubectl logs -n operators deployment/website-operator --tail=5
```

Now it looks in the right place, and is still `forbidden`.

## 3. Correct who has the permission

```bash
kubectl get rolebinding website-operator -n shop -o yaml
kubectl patch rolebinding website-operator -n shop --type json -p '[{"op":"replace","path":"/subjects/0/namespace","value":"operators"}]'
sleep 10
kubectl logs -n operators deployment/website-operator --tail=5
```

The RoleBinding had a ServiceAccount of the namespace `default`. The one of the operator is in `operators`. Now it can read the objects, but not create a Deployment.

## 4. Add what is missing

```bash
kubectl patch role website-operator -n shop --type json -p '[{"op":"replace","path":"/rules/2/verbs","value":["get","list","watch","create","patch","delete"]}]'
sleep 20
kubectl get websites,deployments -n shop
```

`home` and `blog` are `Running`. `old-sale` is gone: the operator deleted its Deployment, and then its finalizer.

## Good to know

- `kubectl auth can-i create deployments -n shop --as=system:serviceaccount:operators:website-operator` tests a permission without the operator.
- A finalizer says that somebody must do something before the object goes away. If you remove it by hand, what the operator created can stay forever.
- `kubectl apply` needs `get`, `create` and `patch`.
- An object of a CustomResourceDefinition that nobody handles has no `status`. This is a quick sign that the operator does not see it.

## Read more

- [Kubernetes: Operator pattern](https://kubernetes.io/docs/concepts/extend-kubernetes/operator/)
- [Kubernetes: Finalizers](https://kubernetes.io/docs/concepts/overview/working-with-objects/finalizers/)
