# Release new versions with little risk

A Service of Kubernetes divides the traffic by the number of Pods. With Istio, the weights decide, so 10% does not need ten Pods.

Run every command on `lab-cp`.

## 1. Look at the subsets

```bash
kubectl get destinationrule -n shop -o yaml | grep -A 8 'host:'
```

The names of the subsets go in the VirtualService.

## 2. Create the two VirtualServices

```bash
kubectl apply -f - <<'EOF'
apiVersion: networking.istio.io/v1
kind: VirtualService
metadata:
  name: reviews
  namespace: shop
spec:
  hosts: [reviews]
  http:
    - route:
        - destination:
            host: reviews
            subset: v1
          weight: 90
        - destination:
            host: reviews
            subset: v2
          weight: 10
---
apiVersion: networking.istio.io/v1
kind: VirtualService
metadata:
  name: orders
  namespace: shop
spec:
  hosts: [orders]
  http:
    - route:
        - destination:
            host: orders
            subset: v1
      mirror:
        host: orders
        subset: v2
      mirrorPercentage:
        value: 100
EOF
```

- `weight` divides the requests between the two destinations. Use numbers that add up to 100
- `mirror` sends a copy, and the proxy throws its answer away. The user sees only `v1`

## 3. Confirm

```bash
sleep 5
kubectl exec -n shop deploy/web -c nginx -- sh -c 'for i in $(seq 100); do curl -s http://reviews; done' | sort | uniq -c
kubectl exec -n shop deploy/web -c nginx -- curl -s http://orders/test
sleep 1
kubectl logs -n shop deploy/orders-v2 -c nginx --tail=1
```

About 10 of the 100 answers are from `v2`. The answer of `orders` is from `v1`, and the log of `v2` has the same request.

## Good to know

- To finish the release, change the weights little by little: 50 and 50, then 0 and 100. To go back, one change is enough.
- The copies have `-shadow` at the end of the header `Host`, so the application can see that they are copies.
- A copy does everything that a real request does. Take care with an application that writes in a database or sends messages.
- For TCP, the weights are the same, under `tcp` in place of `http`. They divide connections, and not requests.

## Read more

- [Istio: Traffic Shifting](https://istio.io/latest/docs/tasks/traffic-management/traffic-shifting/)
- [Istio: Mirroring](https://istio.io/latest/docs/tasks/traffic-management/mirroring/)
