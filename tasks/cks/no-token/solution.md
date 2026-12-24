# Do not give a token to Pods that do not need it

Kubernetes puts the token of the ServiceAccount in every container. Who gets into the container can use it to talk to the API server. `automountServiceAccountToken: false` stops that. The field is in two places: in the ServiceAccount, for all its Pods, and in the Pod, which is stronger.

Run every command on `lab-cp`.

## 1. See what is there

```bash
kubectl get deployments -n front -o custom-columns='NAME:.metadata.name,ACCOUNT:.spec.template.spec.serviceAccountName,TOKEN:.spec.template.spec.automountServiceAccountToken'
```

`web` and `cache` use `default`. `cache` also has `true` in its Pods, so a change in the ServiceAccount does nothing for it.

## 2. Change the ServiceAccount

```bash
kubectl patch serviceaccount default -n front -p '{"automountServiceAccountToken": false}'
```

This is for the new Pods that use `default`. `reporter` has its own ServiceAccount, so nothing changes there.

## 3. Change cache

```bash
kubectl edit deployment cache -n front
```

In `spec.template.spec`, change `automountServiceAccountToken` to `false`, or delete the line. The same with one command:

```bash
kubectl patch deployment cache -n front -p '{"spec": {"template": {"spec": {"automountServiceAccountToken": false}}}}'
```

The Deployment makes a new Pod.

## 4. Make a new Pod for web

The Pod that runs still has the token, because Kubernetes only decides this when it creates the Pod:

```bash
kubectl rollout restart deployment web -n front
kubectl rollout status deployment web -n front
kubectl rollout status deployment cache -n front
```

## 5. Confirm

```bash
kubectl get pods -n front -o custom-columns='NAME:.metadata.name,VOLUMES:.spec.volumes[*].name'
```

Only the Pod of `reporter` has a volume that starts with `kube-api-access`. That volume has the token. An old Pod can stay in the list for some seconds, until it ends.

## Good to know

- In the ServiceAccount, the field is at the top level, next to `metadata`. In a Pod, it is in `spec`.
- The token of a Pod expires, and the kubelet renews it. It stops working when the Pod is deleted.
- Give each application its own ServiceAccount. Then a permission for one is not a permission for all.

## Read more

- [Configure Service Accounts for Pods](https://kubernetes.io/docs/tasks/configure-pod-container/configure-service-account/)
- [Service Accounts](https://kubernetes.io/docs/concepts/security/service-accounts/)
