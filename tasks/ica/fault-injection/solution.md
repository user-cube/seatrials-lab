# Test an application with faults that you create

The proxy of the client makes the fault, before the request leaves. `ratings` does not know about it, and the other users do not feel it.

Run every command on `lab-cp`.

## 1. See the normal answer

```bash
kubectl exec -n shop deploy/web -c nginx -- curl -s -o /dev/null -w '%{http_code} %{time_total}\n' http://ratings
```

## 2. Create the VirtualService

```bash
kubectl apply -f - <<'EOF'
apiVersion: networking.istio.io/v1
kind: VirtualService
metadata:
  name: ratings
  namespace: shop
spec:
  hosts: [ratings]
  http:
    - match:
        - headers:
            x-test:
              exact: delay
      fault:
        delay:
          percentage:
            value: 100
          fixedDelay: 3s
      route:
        - destination:
            host: ratings
    - match:
        - headers:
            x-test:
              exact: error
      fault:
        abort:
          percentage:
            value: 100
          httpStatus: 503
      route:
        - destination:
            host: ratings
    - route:
        - destination:
            host: ratings
EOF
```

- `delay` makes the request wait, and `abort` answers with an error. One rule can have both
- `percentage` is the part of the requests that get the fault. Write it always, so that nobody has to guess
- Every rule needs a `route`, also the one that only gives errors
- The last rule is for the normal requests

## 3. Confirm

```bash
sleep 5
kubectl exec -n shop deploy/web -c nginx -- curl -s -o /dev/null -w '%{http_code} %{time_total}\n' -H 'x-test: delay' http://ratings
kubectl exec -n shop deploy/web -c nginx -- curl -s -o /dev/null -w '%{http_code} %{time_total}\n' -H 'x-test: error' http://ratings
kubectl exec -n shop deploy/web -c nginx -- curl -s -o /dev/null -w '%{http_code} %{time_total}\n' http://ratings
```

The first one takes 3 seconds, the second one gives a `503`, and the last one is as before.

## Good to know

- The retries and the timeout of the same rule do not work together with a fault. To test the timeout of a service, put the fault in the next one.
- In the log of the proxy, the flag `DI` is a delay that Istio made, and `FI` is an error that Istio made.
- For gRPC, use `grpcStatus` in place of `httpStatus`.
- Remove the faults after the test: `kubectl delete virtualservice ratings -n shop`.

## Read more

- [Istio: Fault Injection](https://istio.io/latest/docs/tasks/traffic-management/fault-injection/)
- [Istio: Virtual Service, HTTPFaultInjection](https://istio.io/latest/docs/reference/config/networking/virtual-service/#HTTPFaultInjection)
