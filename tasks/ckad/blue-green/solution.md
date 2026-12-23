# Move all the users to a new version at once

This is a blue/green release. Both versions run with all their Pods, and the selector of the Service decides which one gets the users. The change is immediate, and so is going back.

Run every command on `lab-cp`.

## 1. See how the Service finds its Pods

```bash
kubectl get deployment,service -n portal -o wide
```

The Service selects `app=web,version=blue`.

## 2. Start the new version

```bash
kubectl get deployment web-blue -n portal -o yaml | sed 's/blue/green/g; s/nginx:stable-alpine/nginx:alpine/' > green.yaml
vi green.yaml
```

Check the name, the three labels `version: green`, and the image. Delete the lines of `metadata` that belong to the old Deployment: `annotations`, `creationTimestamp`, `generation`, `resourceVersion` and `uid`, and all of `status`. You can also write the file yourself:

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: web-green
  namespace: portal
spec:
  replicas: 3
  selector:
    matchLabels:
      app: web
      version: green
  template:
    metadata:
      labels:
        app: web
        version: green
    spec:
      containers:
        - name: nginx
          image: nginx:alpine
          ports:
            - containerPort: 80
```

```bash
kubectl apply -f green.yaml
kubectl rollout status deployment/web-green -n portal
```

Nobody uses it yet. The Service still sends everything to `web-blue`.

## 3. Move the traffic

```bash
kubectl set selector service web -n portal app=web,version=green
```

## 4. Confirm

```bash
kubectl get pods -n portal -o wide --show-labels
kubectl get endpointslices -n portal -l kubernetes.io/service-name=web
```

The 3 addresses of the Service are the ones of the green Pods.

## Good to know

- To go back, run `kubectl set selector service web -n portal app=web,version=blue`.
- Test the new version before the users get it: `kubectl port-forward -n portal deploy/web-green 8080:80`, or a second Service that selects it.
- A blue/green release needs twice the Pods for a while. A canary release needs only a few more, but then users see both versions.
- Move the traffic only after the new Pods are ready. Otherwise the Service has no address to send it to.

## Read more

- [Labels and Selectors](https://kubernetes.io/docs/concepts/overview/working-with-objects/labels/)
- [Service](https://kubernetes.io/docs/concepts/services-networking/service/)
