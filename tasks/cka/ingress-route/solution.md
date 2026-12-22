# Publish an application with an Ingress

An Ingress sends the hosts and paths of HTTP requests to Services. It does nothing by itself: the controller of its IngressClass does the work.

Run every command on `cka-cp`.

## 1. Look at what exists

```bash
kubectl get ingressclass
kubectl get service,secret -n shop
```

Note that `admin` uses port `8080`, and `store` uses port `80`.

## 2. Create the Ingress

One command writes the file:

```bash
kubectl create ingress shop -n shop --class=traefik \
  --rule='shop.example.com/admin*=admin:8080,tls=shop-tls' \
  --rule='shop.example.com/*=store:80,tls=shop-tls' \
  --dry-run=client -o yaml > ingress.yaml
```

The `*` at the end of a path makes it a `Prefix`. Without it, the path is `Exact`, and `/admin/users` does not work.

The file has this content. You can also save it as `ingress.yaml` yourself:

```yaml
apiVersion: networking.k8s.io/v1
kind: Ingress
metadata:
  name: shop
  namespace: shop
spec:
  ingressClassName: traefik
  tls:
    - hosts:
        - shop.example.com
      secretName: shop-tls
  rules:
    - host: shop.example.com
      http:
        paths:
          - path: /admin
            pathType: Prefix
            backend:
              service:
                name: admin
                port:
                  number: 8080
          - path: /
            pathType: Prefix
            backend:
              service:
                name: store
                port:
                  number: 80
```

```bash
kubectl apply -f ingress.yaml
```

The order of the paths does not matter, because the longest path wins.

## 3. Check the result

```bash
kubectl describe ingress shop -n shop
curl -H 'Host: shop.example.com' http://localhost:30080/
curl -H 'Host: shop.example.com' http://localhost:30080/admin
curl -kv --resolve shop.example.com:30443:127.0.0.1 https://shop.example.com:30443/ 2>&1 | grep -E 'subject:|store'
```

The first `curl` prints `store`, and the second prints `admin`. The last one shows `CN=shop.example.com`, the name in the certificate, and then `store`. If you see `404 page not found` or `CN=TRAEFIK DEFAULT CERT`, the controller has not read the Ingress yet: wait a few seconds, and try again.

`ADDRESS` stays empty in `kubectl get ingress`, because this cluster has no load balancer.

## Good to know

- `kubectl create ingress --help` has examples for rules, TLS and the default backend.
- The Secret of `tls` has the type `kubernetes.io/tls`, and must be in the namespace of the Ingress.
- Without `ingressClassName`, only an IngressClass that is marked as the default takes the Ingress. If there is none, nothing answers.
- `404` means that no rule matches the host and the path. `503` means that the rule matches, but its Service has no Pods that are ready.
- The Gateway API is the newer way to do this. The Ingress API still works, but gets no new features.

## Read more

- [Ingress](https://kubernetes.io/docs/concepts/services-networking/ingress/)
- [Ingress controllers](https://kubernetes.io/docs/concepts/services-networking/ingress-controllers/)
