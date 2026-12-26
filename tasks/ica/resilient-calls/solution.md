# Keep an application working when a Pod fails

The timeout and the retries are about one request, so they are in the VirtualService. To take a Pod out is about the connection to the Service, so it is in the DestinationRule.

Run every command on `lab-cp`.

## 1. See the problem

```bash
kubectl exec -n shop deploy/web -c nginx -- sh -c 'for i in $(seq 12); do curl -s -o /dev/null -w "%{http_code} " http://stock; done'
```

Some of the codes are `500`. The broken Pod is `Running` and ready, so Kubernetes does not take it out.

## 2. Create the two objects

```bash
kubectl apply -f - <<'EOF'
apiVersion: networking.istio.io/v1
kind: VirtualService
metadata:
  name: stock
  namespace: shop
spec:
  hosts: [stock]
  http:
    - route:
        - destination:
            host: stock
      timeout: 2s
      retries:
        attempts: 3
        retryOn: 5xx
---
apiVersion: networking.istio.io/v1
kind: DestinationRule
metadata:
  name: stock
  namespace: shop
spec:
  host: stock
  trafficPolicy:
    outlierDetection:
      consecutive5xxErrors: 3
      interval: 10s
      baseEjectionTime: 5m
      maxEjectionPercent: 50
EOF
```

- `retryOn: 5xx` is necessary. The default list has the connection errors, but not a `500`
- `timeout` is for everything, with the retries inside. `perTryTimeout` is for each one
- `consecutive5xxErrors` is how many errors in a row, and `baseEjectionTime` is how long the Pod stays out. Each new time, it stays out for longer
- `maxEjectionPercent` is the largest part of the Pods that can be out. The default is 10%

## 3. Confirm

```bash
sleep 5
kubectl exec -n shop deploy/web -c nginx -- sh -c 'for i in $(seq 30); do curl -s -o /dev/null -w "%{http_code} " http://stock; done'
kubectl exec -n shop deploy/web -c nginx -- curl -s -o /dev/null -w '%{http_code} %{time_total}\n' http://stock/slow
istioctl proxy-config endpoints deploy/web -n shop --cluster 'outbound|80||stock.shop.svc.cluster.local'
```

Every code is `200`, and `/slow` gives a `504` after 2 seconds. In the last list, the broken Pod has `FAILED` in `OUTLIER CHECK`.

## Good to know

- Each proxy counts the errors by itself. Another client sends some requests to the broken Pod before it takes it out too.
- Do not retry what is not safe to do twice, such as a payment.
- Without a VirtualService, Istio already tries again 2 times, for connection errors only. There is no timeout by default.
- With `localityLbSetting`, the same outlier detection lets the traffic go to another zone when the Pods of this one fail.

## Read more

- [Istio: Request Timeouts](https://istio.io/latest/docs/tasks/traffic-management/request-timeouts/)
- [Istio: Destination Rule](https://istio.io/latest/docs/reference/config/networking/destination-rule/)
- [Istio: Virtual Service, HTTPRetry](https://istio.io/latest/docs/reference/config/networking/virtual-service/#HTTPRetry)
