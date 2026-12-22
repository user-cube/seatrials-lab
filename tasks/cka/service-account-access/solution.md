# Give a ServiceAccount access to Deployments

The access is for one namespace, so use a Role and a RoleBinding. Both go in `apps`, where the Deployments are. The ServiceAccount stays in `ci`.

Run every command on `cka-cp`.

## 1. Create the ServiceAccount

```bash
kubectl create serviceaccount deployer -n ci
```

## 2. Create the Role

```bash
kubectl create role deployer -n apps --verb=get,list,watch,update,patch --resource=deployments.apps
```

## 3. Bind the Role to the ServiceAccount

`--serviceaccount` takes the namespace and the name:

```bash
kubectl create rolebinding deployer -n apps --role=deployer --serviceaccount=ci:deployer
```

## 4. Test it

```bash
kubectl auth can-i patch deployments -n apps --as=system:serviceaccount:ci:deployer
kubectl auth can-i delete deployments -n apps --as=system:serviceaccount:ci:deployer
kubectl auth can-i --list -n apps --as=system:serviceaccount:ci:deployer
```

The first answer is `yes` and the second is `no`.

## Good to know

| Binding | Role | Where the access applies |
|---|---|---|
| RoleBinding | Role | The namespace of both |
| RoleBinding | ClusterRole | Only the namespace of the RoleBinding |
| ClusterRoleBinding | ClusterRole | Every namespace |
