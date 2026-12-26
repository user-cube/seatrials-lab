# Repair the routes of an application

`istioctl analyze` finds the references that go nowhere. What it does not find, you see in the configuration of the proxy.

Run every command on `lab-cp`.

## 1. Ask Istio

```bash
istioctl analyze -n shop || true
```

It shows that the selector of the Gateway matches no Pod.

## 2. Repair the Gateway

```bash
kubectl get pods -n istio-system --show-labels | grep ingressgateway
kubectl patch gateways.networking.istio.io shop -n shop --type=merge -p '{"spec":{"selector":{"istio":"ingressgateway"}}}'
```

The label of the Pod is `istio=ingressgateway`, and the Gateway had `ingress-gateway`. No proxy took the Gateway, so nothing opened the port.

## 3. Repair the subset

```bash
kubectl get pods -n shop -l app=reviews --show-labels
kubectl get destinationrule reviews -n shop -o yaml | grep -A 8 subsets
istioctl proxy-config endpoints deploy/web -n shop | grep reviews
```

The subset `v2` has no address in the last list. It looks for the label `version: "2"`, and the Pods have `version: v2`.

```bash
kubectl patch destinationrule reviews -n shop --type=json -p '[{"op":"replace","path":"/spec/subsets/1/labels/version","value":"v2"}]'
```

## 4. Repair the protocol

```bash
kubectl get service api -n shop -o yaml | grep -A 5 ports
```

The VirtualService is correct. But the name of the port is `tcp-api`, and Istio takes the protocol from the start of this name. With TCP, the proxy does not read paths, so the rules for HTTP do nothing.

```bash
kubectl patch service api -n shop --type=json -p '[{"op":"replace","path":"/spec/ports/0/name","value":"http"}]'
```

## 5. Confirm

```bash
sleep 5
curl -H 'Host: shop.example.com' http://lab-cp:30080
kubectl exec -n shop deploy/web -c nginx -- curl -s -H 'x-group: beta' http://reviews
kubectl exec -n shop deploy/web -c nginx -- curl -s http://api/list
```

The answers are `web v1 /`, `reviews v2 /` and `api v1 /v2/list`.

## Good to know

- `istioctl analyze` also reads files, before you apply them: `istioctl analyze shop.yaml`.
- `istioctl x describe pod <pod> -n shop` says which rules of Istio a Pod has, and the protocol of its ports.
- The field `appProtocol` of the Service says the protocol too, and wins over the name of the port.
- The flags in the log of the proxy say what happened: `NR` is no route, `UH` is no healthy Pod, and `UF` is a connection that failed.

## Read more

- [Istio: Diagnose your Configuration with Istioctl Analyze](https://istio.io/latest/docs/ops/diagnostic-tools/istioctl-analyze/)
- [Istio: Traffic Management Problems](https://istio.io/latest/docs/ops/common-problems/network-issues/)
- [Istio: Protocol Selection](https://istio.io/latest/docs/ops/configuration/traffic-management/protocol-selection/)
