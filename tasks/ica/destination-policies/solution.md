# Set how the mesh connects to two services

A VirtualService says where a request goes. A DestinationRule says how the connection is made: which Pod of the Service, how many connections, and with which TLS.

Run every command on `lab-cp`.

## 1. See the problem

```bash
kubectl exec -n shop deploy/web -c nginx -- sh -c 'for i in 1 2 3 4 5 6; do curl -s -H "x-user: ana" http://cart; done'
```

The same user reaches different Pods.

## 2. Create the two rules

```bash
kubectl apply -f - <<'EOF'
apiVersion: networking.istio.io/v1
kind: DestinationRule
metadata:
  name: cart
  namespace: shop
spec:
  host: cart
  trafficPolicy:
    loadBalancer:
      consistentHash:
        httpHeaderName: x-user
---
apiVersion: networking.istio.io/v1
kind: DestinationRule
metadata:
  name: search
  namespace: shop
spec:
  host: search
  trafficPolicy:
    connectionPool:
      tcp:
        maxConnections: 1
      http:
        http1MaxPendingRequests: 1
        http2MaxRequests: 1
        maxRequestsPerConnection: 1
EOF
```

- `consistentHash` makes a number from the header, and the number chooses the Pod. It can also use a cookie, the address of the client or a parameter of the query
- `maxConnections` is for the connections, and `http1MaxPendingRequests` for the requests that wait for one
- `http2MaxRequests` is the limit of requests at the same time. In spite of the name, it is for HTTP/1.1 too

## 3. Confirm

```bash
sleep 5
kubectl exec -n shop deploy/web -c nginx -- sh -c 'for i in 1 2 3 4 5 6; do curl -s -H "x-user: ana" http://cart; done'
kubectl exec -n shop deploy/web -c nginx -- sh -c 'for i in 1 2 3 4 5 6 7 8 9 10; do curl -s -o /dev/null -w "%{http_code} " http://search & done; wait'
```

`ana` always gets the same Pod. Of the ten requests, most get a `503`.

## Good to know

- The limits are for each proxy of a client, and not for the whole Service. With three Pods of `web`, `search` can have three connections.
- A `503` that comes from the limit has the flag `UO` in the log of the proxy, and the header `x-envoy-overloaded: true`.
- When the number of Pods changes, some users change to another Pod. Do not use this to keep data that you cannot lose.
- The default is `LEAST_REQUEST`: the Pod with fewer open requests. `ROUND_ROBIN` and `RANDOM` are the other simple ones.
- A subset can have its own `trafficPolicy`, which wins over the one of the rule.

## Read more

- [Istio: Destination Rule](https://istio.io/latest/docs/reference/config/networking/destination-rule/)
- [Istio: Circuit Breaking](https://istio.io/latest/docs/tasks/traffic-management/circuit-breaking/)
