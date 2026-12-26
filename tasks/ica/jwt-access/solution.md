# Accept only users with a token

Two objects share the work. The RequestAuthentication says which tokens are good. The AuthorizationPolicy says what each user can do, and that a token is necessary.

Run every command on `lab-cp`.

## 1. See what a token has

```bash
cat /opt/login/jwks.json
cut -d. -f2 /opt/login/ana.txt | tr '_-' '/+' | base64 -d 2>/dev/null; echo
```

The token says who gave it (`iss`), who the user is (`sub`), and the group.

## 2. Create the two objects

```bash
kubectl apply -f - <<EOF
apiVersion: security.istio.io/v1
kind: RequestAuthentication
metadata:
  name: api
  namespace: shop
spec:
  selector:
    matchLabels:
      app: api
  jwtRules:
    - issuer: https://login.example.com
      jwks: '$(cat /opt/login/jwks.json)'
---
apiVersion: security.istio.io/v1
kind: AuthorizationPolicy
metadata:
  name: api
  namespace: shop
spec:
  selector:
    matchLabels:
      app: api
  action: ALLOW
  rules:
    - from:
        - source:
            requestPrincipals: ["https://login.example.com/*"]
      to:
        - operation:
            notPaths: [/admin, /admin/*]
    - from:
        - source:
            requestPrincipals: ["https://login.example.com/*"]
      to:
        - operation:
            paths: [/admin, /admin/*]
      when:
        - key: request.auth.claims[group]
          values: [admins]
EOF
```

- `jwks` has the public keys in the object itself. With `jwksUri`, Istio takes them from an address, and this is the usual way
- `requestPrincipals` is the issuer and the user, with a `/` between them. It exists only when the token is good, so a request without one matches no rule
- `request.auth.claims[group]` reads a claim of the token

## 3. Confirm

```bash
sleep 5
for user in ana rui; do
  for path in list admin; do
    kubectl exec -n shop deploy/web -c nginx -- curl -s -o /dev/null -w "$user /$path %{http_code}\n" -H "Authorization: Bearer $(cat /opt/login/$user.txt)" http://api/$path
  done
done
kubectl exec -n shop deploy/web -c nginx -- curl -s -o /dev/null -w 'no token %{http_code}\n' http://api/list
kubectl exec -n shop deploy/web -c nginx -- curl -s -o /dev/null -w 'false token %{http_code}\n' -H 'Authorization: Bearer not.a.token' http://api/list
```

Only `ana` in `/admin` and the request without a token get a `403`. The false token gets a `401`.

## Good to know

- A RequestAuthentication alone refuses the false tokens, but lets the requests without a token in. This is the mistake that most people make.
- Each rule of an AuthorizationPolicy needs all of its parts: `from`, `to` and `when`. Between rules, one that matches is enough.
- To accept a token only in one place, put the RequestAuthentication on the ingress gateway, in `istio-system`.
- `forwardOriginalToken: true` sends the token to the application. Without it, the proxy removes it after the check.

## Read more

- [Istio: JWT Token](https://istio.io/latest/docs/tasks/security/authorization/authz-jwt/)
- [Istio: Request authentication](https://istio.io/latest/docs/reference/config/security/request_authentication/)
