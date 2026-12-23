# Repair an Ingress that does not answer

An Ingress has to match three things: the class of a controller that exists, the ports of the Services, and the paths of the requests. Here, all three are wrong, so correct one and test again.

Run every command on `lab-cp`.

## 1. Look at the Ingress and what it uses

```bash
kubectl describe ingress wiki -n docs
kubectl get ingressclass
kubectl get service -n docs
```

- The Ingress has the class `nginx`, but the cluster only has `traefik`. No controller reads it, so the answer is always `404`.
- It sends `/` to port `80` of `wiki`, but that Service uses port `8080`.
- `/files` has the type `Exact`, so `/files/2026` does not match it and goes to `wiki`. With this controller, `/files` goes to `wiki` too.

## 2. Correct the three

```bash
kubectl edit ingress wiki -n docs
```

The `spec` should look like this:

```yaml
spec:
  ingressClassName: traefik
  rules:
    - host: wiki.example.com
      http:
        paths:
          - path: /files
            pathType: Prefix
            backend:
              service:
                name: files
                port:
                  number: 80
          - path: /
            pathType: Prefix
            backend:
              service:
                name: wiki
                port:
                  number: 8080
```

## 3. Confirm

Wait a few seconds, so that the controller reads the change:

```bash
curl -H 'Host: wiki.example.com' http://localhost:30080/
curl -H 'Host: wiki.example.com' http://localhost:30080/files
curl -H 'Host: wiki.example.com' http://localhost:30080/files/2026
```

They print `wiki`, `files` and `files`.

## Good to know

- Start with the class. If no controller reads the Ingress, nothing else matters.
- `Prefix` compares whole parts of the path: `/files` matches `/files/2026`, but not `/files2`.
- The port in an Ingress is the port of the Service, not the one of the container. You can also use its name, with `name` instead of `number`.
- `ADDRESS` stays empty in `kubectl get ingress`, because this cluster has no load balancer. It is not a fault here.
- If everything in the Ingress is right, look at the Service: `kubectl get endpointslices -n docs` shows if it has Pods.

## Read more

- [Ingress](https://kubernetes.io/docs/concepts/services-networking/ingress/)
- [Ingress controllers](https://kubernetes.io/docs/concepts/services-networking/ingress-controllers/)
