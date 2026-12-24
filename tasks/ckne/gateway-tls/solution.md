# Add HTTPS to a Gateway with cert-manager

A listener with HTTPS needs a certificate in a Secret. cert-manager reads the annotation of the Gateway, asks the Issuer for the certificate, and writes the Secret. Later, it also renews it.

Run every command on `lab-cp`.

## 1. See what is there

```bash
kubectl get gateway,httproute,issuer -n shop
kubectl get gateway web -n shop -o yaml
```

## 2. Change the Gateway

```bash
kubectl edit gateway web -n shop
```

Add the annotation `cert-manager.io/issuer`, and the listener `https`. The whole object, without an editor:

```bash
kubectl apply -f - <<'EOF'
apiVersion: gateway.networking.k8s.io/v1
kind: Gateway
metadata:
  name: web
  namespace: shop
  annotations:
    networking.istio.io/service-type: ClusterIP
    cert-manager.io/issuer: lab-ca
spec:
  gatewayClassName: istio
  listeners:
    - name: http
      protocol: HTTP
      port: 80
    - name: https
      protocol: HTTPS
      port: 443
      hostname: shop.example.com
      tls:
        mode: Terminate
        certificateRefs:
          - name: shop-tls
EOF
```

- cert-manager takes the name in the certificate from `hostname`, and the name of the Secret from `certificateRefs`
- `mode: Terminate` means that the Gateway opens the TLS, and talks to the application with HTTP
- The HTTPRoute has no name of a listener in `parentRefs`, so it uses both

## 3. Confirm

```bash
kubectl wait certificate shop-tls -n shop --for=condition=Ready
sleep 5
kubectl get secret lab-ca -n shop -o jsonpath='{.data.tls\.crt}' | base64 -d > ca.crt
ip=$(kubectl get service web-istio -n shop -o jsonpath='{.spec.clusterIP}')
curl --cacert ca.crt --resolve shop.example.com:443:$ip https://shop.example.com
```

It shows `store`. `--resolve` gives `curl` the address of the name, because no DNS has it, and `--cacert` is the authority that it trusts.

## Good to know

- For an Issuer of the whole cluster, use the annotation `cert-manager.io/cluster-issuer`.
- If the certificate does not get ready, follow the chain: `kubectl describe certificate`, `certificaterequest` and, with Let's Encrypt, `order` and `challenge`.
- The state of each listener is in `status.listeners` of the Gateway. `ResolvedRefs: False` means that the Secret is missing or not right.
- If the Secret is in another namespace, that namespace needs a ReferenceGrant.
- To send HTTP to HTTPS, use an HTTPRoute for the listener `http` with the filter `RequestRedirect`.

## Read more

- [Gateway API: TLS](https://gateway-api.sigs.k8s.io/guides/user-guides/tls/)
- [cert-manager: Gateway resources](https://cert-manager.io/docs/usage/gateway/)
