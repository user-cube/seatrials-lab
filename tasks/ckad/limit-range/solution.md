# Give default limits to a namespace

A LimitRange works on each container of a namespace. When a Pod is created, it fills in the values that are missing, and refuses the ones that are out of its limits.

Run every command on `lab-cp`.

## 1. Create the LimitRange

`kubectl create` can not make one, so start from the example in the [documentation](https://kubernetes.io/docs/concepts/policy/limit-range/). Save this as `defaults.yaml`:

```yaml
apiVersion: v1
kind: LimitRange
metadata:
  name: defaults
  namespace: dev
spec:
  limits:
    - type: Container
      defaultRequest:
        cpu: 50m
        memory: 64Mi
      default:
        cpu: 100m
        memory: 128Mi
      max:
        memory: 256Mi
```

```bash
kubectl apply -f defaults.yaml
kubectl describe limitrange defaults -n dev
```

The names are easy to mix up: `defaultRequest` is for the requests, and `default` is for the limits.

## 2. Make new Pods

The LimitRange only looks at Pods when they are created. The 2 Pods of `web` are older, so they still have nothing. Replace them:

```bash
kubectl rollout restart deployment/web -n dev
kubectl rollout status deployment/web -n dev
```

## 3. Confirm

```bash
kubectl get pods -n dev -o custom-columns='NAME:.metadata.name,REQUESTS:.spec.containers[0].resources.requests,LIMITS:.spec.containers[0].resources.limits'
```

The 2 new Pods have the values, and the Deployment does not. For a few seconds, the old Pods are still in the list, with `<none>`.

Try a container that asks for too much. The cluster refuses it, and creates nothing:

```bash
kubectl create -n dev --dry-run=server -f - <<'EOF'
apiVersion: v1
kind: Pod
metadata:
  name: large
spec:
  containers:
    - name: large
      image: nginx:alpine
      resources:
        limits:
          memory: 512Mi
EOF
```

It says `maximum memory usage per Container is 256Mi, but limit is 512Mi`.

## Good to know

- A LimitRange is for each container. A ResourceQuota is for the sum of the namespace. They work well together: the defaults let a Pod without values enter a namespace with a quota.
- A container with a limit and no request gets a request with the same value as the limit, not the one of `defaultRequest`.
- `min` sets the smallest value, and `type: Pod` counts all the containers of a Pod together.
- `kubectl explain limitrange.spec.limits` lists the fields.

## Read more

- [Limit Ranges](https://kubernetes.io/docs/concepts/policy/limit-range/)
- [Resource Management for Pods and Containers](https://kubernetes.io/docs/concepts/configuration/manage-resources-containers/)
