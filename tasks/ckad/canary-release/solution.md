# Give a new version to some of the users

This is a canary release. A second Deployment runs the new version, and one Service sends traffic to the Pods of both. The Service treats every Pod the same, so the number of Pods decides the share: 1 of 5 is 20%.

Run every command on `lab-cp`.

## 1. See how the Service finds its Pods

```bash
kubectl get deployment,service -n shop -o wide
kubectl get pods -n shop --show-labels
```

The Service selects `app=web,track=stable`. The new Pods need another value for `track`, so the Service would not find them.

## 2. Create the second Deployment

```bash
kubectl get deployment web -n shop -o yaml > canary.yaml
vi canary.yaml
```

Change the name, the replicas, the label `track` in both places, and the image. You can also write the file yourself:

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: web-canary
  namespace: shop
spec:
  replicas: 1
  selector:
    matchLabels:
      app: web
      track: canary
  template:
    metadata:
      labels:
        app: web
        track: canary
    spec:
      containers:
        - name: nginx
          image: nginx:alpine
          ports:
            - containerPort: 80
```

```bash
kubectl apply -f canary.yaml
```

## 3. Let the Service find both

```bash
kubectl set selector service web -n shop app=web
```

This replaces the whole selector, so only the label that both versions have is left.

## 4. Keep 5 Pods in total

```bash
kubectl scale deployment web -n shop --replicas=4
```

## 5. Confirm

```bash
kubectl get deployment -n shop -o wide
kubectl get endpointslices -n shop -l kubernetes.io/service-name=web
```

The Service has 5 addresses.

## Good to know

- To finish the release, set the new image in `web`, and delete `web-canary`. To stop it, only delete `web-canary`.
- In a blue/green release, both versions run with all their Pods, and the selector of the Service moves from one to the other at once.
- A share that does not depend on the number of Pods needs more than a Service, such as the weights of an HTTPRoute.

## Read more

- [Canary deployments](https://kubernetes.io/docs/concepts/workloads/management/#canary-deployments)
- [Labels and Selectors](https://kubernetes.io/docs/concepts/overview/working-with-objects/labels/)
