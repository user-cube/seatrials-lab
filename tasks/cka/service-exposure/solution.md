# Expose an application with Services

The Service `web` has two faults: its selector matches no Pod, and it sends traffic to a port where nothing listens.

Run every command on `lab-cp`.

## 1. Look at the endpoints

```bash
kubectl get endpointslices -n shop -l kubernetes.io/service-name=web
kubectl describe service web -n shop
kubectl get pods -n shop --show-labels
```

The Service has no endpoints. It looks for `app=website`, and the Pods have `app=web`.

## 2. Find the port of the container

```bash
kubectl get deployment web -n shop -o jsonpath='{.spec.template.spec.containers[0].ports}'
```

nginx listens on `8080`, in a port called `http`. The Service sends traffic to `80`.

## 3. Correct the Service

```bash
kubectl edit service web -n shop
```

Change two values, and leave the rest as it is: `app: website` becomes `app: web`, and `targetPort: 80` becomes `targetPort: http`.

```yaml
spec:
  selector:
    app: web
  ports:
    - port: 80
      targetPort: http
```

`wget` says `Connection refused` when either value is still wrong. Look at the endpoints to know which one:

```bash
kubectl get endpointslices -n shop -l kubernetes.io/service-name=web
```

Without addresses, the selector is wrong. With addresses and port `80`, `targetPort` is wrong. The right result has the addresses of the two Pods and port `8080`.

A `targetPort` can be the name of the port in the container. Then the Service keeps working if the number changes.

## 4. Create the NodePort Service

`kubectl expose` writes most of it:

```bash
kubectl expose deployment web -n shop --name=web-public --type=NodePort --port=80 --target-port=http --dry-run=client -o yaml > web-public.yaml
```

Open the file, and add only the line `nodePort: 30080`:

```bash
vim web-public.yaml
```

```yaml
  ports:
    - port: 80
      targetPort: http
      nodePort: 30080
```

```bash
kubectl apply -f web-public.yaml
```

## 5. Confirm

```bash
kubectl exec -n shop deploy/client -- wget -qO- -T 2 web
curl http://10.110.0.11:30080
curl http://10.110.0.12:30080
```

A NodePort answers on every node, also on a node without Pods of `web`.

## Read more

- [Service](https://kubernetes.io/docs/concepts/services-networking/service/)
- [Debug Services](https://kubernetes.io/docs/tasks/debug/debug-application/debug-service/)
