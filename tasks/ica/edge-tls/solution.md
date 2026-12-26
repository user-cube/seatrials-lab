# Use HTTPS in the ingress gateway

The certificates go in Secrets, and the Gateway says the name of the Secret for each host. The encryption ends in the ingress gateway.

Run every command on `lab-cp`.

## 1. Look at what exists

```bash
ls /opt/tls
kubectl get gateways.networking.istio.io shop -n shop -o yaml
```

## 2. Create the Secrets

```bash
kubectl create secret tls shop -n istio-system --cert=/opt/tls/shop.crt --key=/opt/tls/shop.private
kubectl create secret tls partners -n istio-system --cert=/opt/tls/partners.crt --key=/opt/tls/partners.private
kubectl create secret generic partners-cacert -n istio-system --from-file=cacert=/opt/tls/clients-ca.crt
```

- The Secrets must be in the namespace of the ingress gateway, which is `istio-system`, and not in the one of the Gateway
- The certificate that checks the clients goes in a Secret with the same name and `-cacert` at the end

## 3. Change the Gateway

```bash
kubectl apply -f - <<'EOF'
apiVersion: networking.istio.io/v1
kind: Gateway
metadata:
  name: shop
  namespace: shop
spec:
  selector:
    istio: ingressgateway
  servers:
    - port:
        number: 80
        name: http
        protocol: HTTP
      hosts: [shop.example.com]
      tls:
        httpsRedirect: true
    - port:
        number: 443
        name: https-shop
        protocol: HTTPS
      hosts: [shop.example.com]
      tls:
        mode: SIMPLE
        credentialName: shop
    - port:
        number: 443
        name: https-partners
        protocol: HTTPS
      hosts: [partners.example.com]
      tls:
        mode: MUTUAL
        credentialName: partners
EOF
```

- `SIMPLE` is the usual HTTPS: only the server has a certificate
- `MUTUAL` also asks for the certificate of the client
- `httpsRedirect` answers with a `301` to everything that comes with HTTP
- The two servers have the same port. The name that the client asks for (SNI) chooses between them

## 4. Confirm

```bash
sleep 5
curl --cacert /opt/tls/ca.crt --resolve shop.example.com:30443:10.110.0.11 https://shop.example.com:30443/cart
curl -s -o /dev/null -w '%{http_code}\n' -H 'Host: shop.example.com' http://lab-cp:30080
curl --cacert /opt/tls/ca.crt --resolve partners.example.com:30443:10.110.0.11 --cert /opt/tls/client.crt --key /opt/tls/client.private https://partners.example.com:30443
curl --cacert /opt/tls/ca.crt --resolve partners.example.com:30443:10.110.0.11 https://partners.example.com:30443
```

The first three give `web v1 /cart`, `301` and `api v1 /`. The last one fails, because it has no certificate.

## Good to know

- `istioctl proxy-config secret deploy/istio-ingressgateway -n istio-system` shows the certificates that the gateway has. When a Secret is missing, the connection closes with no answer.
- One Secret can also have everything: `tls.crt`, the private key, and `ca.crt`.
- A new certificate in the Secret arrives at the gateway without a restart.
- `PASSTHROUGH` does not open the encryption. The application has the certificate, and the VirtualService uses `tls` with `sniHosts`.

## Read more

- [Istio: Secure Gateways](https://istio.io/latest/docs/tasks/traffic-management/ingress/secure-ingress/)
- [Istio: Gateway](https://istio.io/latest/docs/reference/config/networking/gateway/)
