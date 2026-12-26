# Repair the control plane of Istio

When `istiod` stops, the proxies continue with the last configuration that they got. That is why the applications answer. What stops is everything that is new: Pods, rules and certificates.

Run every command on `lab-cp`.

## 1. See why there are no new Pods

```bash
kubectl get pods -n shop
kubectl get events -n shop --field-selector reason=FailedCreate | tail -2
```

The API server asks a webhook to add the proxy to each new Pod, and gets no answer. The webhook is `istiod`.

## 2. Repair istiod

```bash
kubectl get pods -n istio-system
kubectl describe pod -n istio-system -l app=istiod | tail -5
kubectl get deployment istiod -n istio-system -o yaml | grep -A 2 nodeSelector
```

The Pod is `Pending`: it asks for a node with the label `node-role=mesh`, and there is none.

```bash
kubectl patch deployment istiod -n istio-system --type=merge -p '{"spec":{"template":{"spec":{"nodeSelector":null}}}}'
kubectl rollout status deployment/istiod -n istio-system --timeout=180s
```

## 3. Repair the Service

`istiod` runs, but the webhooks still fail.

```bash
kubectl run test -n shop --image=nginx:alpine --dry-run=server || true
kubectl get service istiod -n istio-system -o yaml | grep -B 3 'targetPort'
```

The error says that the connection was refused. The port `443` of the Service goes to `15071`, and `istiod` has the webhooks on `15017`.

```bash
kubectl patch service istiod -n istio-system -p '{"spec":{"ports":[{"port":443,"targetPort":15017}]}}'
```

## 4. Create the Pods that are missing

The Deployment tries again by itself, but it can take some minutes. A restart is faster.

```bash
sleep 5
kubectl rollout restart deployment orders -n shop
kubectl rollout status deployment/orders -n shop --timeout=180s
```

## 5. Confirm

```bash
kubectl get pods -n shop
istioctl proxy-status
```

The three Pods of `orders` show `2/2`, and every proxy is in the list.

## Good to know

- The ports of `istiod`: `15012` for the configuration and the certificates, `15017` for the webhooks (`443` in the Service), and `15014` for the metrics.
- `kubectl logs -n istio-system deploy/istiod` shows the objects that it can not use, and the proxies that connect.
- The certificates of the proxies last 24 hours. If `istiod` stops for longer, the mutual TLS stops too.
- `kubectl get mutatingwebhookconfigurations` and `kubectl get validatingwebhookconfigurations` show the webhooks, and the Service that each one uses.

## Read more

- [Istio: Sidecar Injection Problems](https://istio.io/latest/docs/ops/common-problems/injection/)
- [Istio: Configuration Validation Problems](https://istio.io/latest/docs/ops/common-problems/validation/)
- [Istio: Ports used by Istio](https://istio.io/latest/docs/ops/deployment/application-requirements/)
