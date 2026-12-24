# Take away the permissions that nobody needs

Kubernetes adds up all the permissions of an account, and no rule takes one away. So find every binding that gives something to the account, not only the first one.

Run every command on `lab-cp`.

## 1. See what the account can do

```bash
kubectl auth can-i --list -n shop --as=system:serviceaccount:ci:deployer
```

The line `*.*` with the verb `[*]` means everything.

## 2. Find the bindings

A ServiceAccount is also in groups, so look for its name and for its namespace:

```bash
kubectl get clusterrolebindings,rolebindings -A -o wide | grep -w ci
```

There are two:

- The ClusterRoleBinding `pipelines` gives `cluster-admin` to `ci/deployer`
- The RoleBinding `team` in `shop` gives `edit` to the group `system:serviceaccounts:ci`, which has every ServiceAccount of `ci`

## 3. Give the account what it needs

```bash
kubectl create role deployer -n shop --verb=get,list,patch --resource=deployments.apps
kubectl create rolebinding deployer -n shop --role=deployer --serviceaccount=ci:deployer
```

## 4. Delete the two bindings

```bash
kubectl delete clusterrolebinding pipelines
kubectl delete rolebinding team -n shop
```

Delete only the bindings. The ClusterRoles `cluster-admin` and `edit` come with Kubernetes, and others use them.

## 5. Confirm

```bash
kubectl auth can-i --list -n shop --as=system:serviceaccount:ci:deployer
kubectl auth can-i delete deployments -n shop --as=system:serviceaccount:ci:deployer
kubectl auth can-i get secrets -n kube-system --as=system:serviceaccount:ci:deployer
```

The list has `deployments.apps` with `[get list patch]`. Its other lines are for every account, such as `/healthz`. The two questions answer `no`.

## Good to know

- Every ServiceAccount is in the groups `system:serviceaccounts`, `system:serviceaccounts:<namespace>` and `system:authenticated`.
- You can not change the `roleRef` of a binding. Delete the binding, and create it again.
- Some permissions give more than they seem. Who can create Pods in a namespace can use its Secrets and its ServiceAccounts. The verbs `escalate`, `bind` and `impersonate` are dangerous too.

## Read more

- [Using RBAC Authorization](https://kubernetes.io/docs/reference/access-authn-authz/rbac/)
- [RBAC Good Practices](https://kubernetes.io/docs/concepts/security/rbac-good-practices/)
