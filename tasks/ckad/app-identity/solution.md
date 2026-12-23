# Give an application the right ServiceAccount

Every Pod talks to the cluster as a ServiceAccount. If you do not choose one, it is `default`, and it has no permissions. RoleBindings connect the accounts to Roles, and the Roles say what they can do.

Run every command on `lab-cp`.

## 1. See the error

```bash
kubectl get pods -n tools
kubectl logs -n tools deploy/inventory
```

The log says:

```
services is forbidden: User "system:serviceaccount:tools:default" cannot list resource "services" ... in the namespace "tools"
```

It has the account, `default`, and what it can not do.

## 2. Find the right account

```bash
kubectl get rolebindings -n tools -o wide
kubectl describe roles -n tools
```

The first command shows which Role each account has. The second shows what the Roles allow:

- `watcher` is for Pods, not for Services
- `keeper` can do everything with Services and Pods, also delete them
- `reader` can only read Services

Use the ServiceAccount of the RoleBinding with `reader`. Which one it is changes each time you start the task. You can also ask the cluster about one account:

```bash
kubectl auth can-i --list -n tools --as=system:serviceaccount:tools:robot-1
```

## 3. Use it

Put its number in the place of `N`:

```bash
kubectl set serviceaccount deployment inventory robot-N -n tools
```

## 4. Confirm

```bash
kubectl rollout status deployment/inventory -n tools
kubectl logs -n tools deploy/inventory
```

The log shows the Services `stock` and `store`.

## Good to know

- In the file of a Pod, the field is `serviceAccountName`. In a Deployment, it is in `spec.template.spec`.
- You can not change the ServiceAccount of a Pod that runs. The Deployment makes new Pods.
- `Unauthorized` means that the cluster does not know who asks. `Forbidden` means that it knows, and says no.
- An application that never talks to the cluster does not need the token of its account: set `automountServiceAccountToken: false`.
- Kubernetes adds up all the permissions of an account. There is no rule that takes one away.

## Read more

- [Configure Service Accounts for Pods](https://kubernetes.io/docs/tasks/configure-pod-container/configure-service-account/)
- [Using RBAC Authorization](https://kubernetes.io/docs/reference/access-authn-authz/rbac/)
