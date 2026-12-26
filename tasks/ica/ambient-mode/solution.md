# Encrypt the traffic of an application without sidecars

In the ambient mode, the Pods have no proxy of their own. A program on each node, `ztunnel`, takes their traffic and sends it with mutual TLS. That is why the Pods do not have to restart.

Run every command on `lab-cp`.

## 1. Install Istio in the ambient mode

```bash
istioctl install -y --set profile=ambient -f /opt/small.yaml
kubectl get pods -n istio-system -o wide
```

- `istiod` is the control plane
- `ztunnel` runs on each node, and encrypts the traffic
- `istio-cni-node` runs on each node too, and sends the traffic of the Pods to `ztunnel`

## 2. Put the namespace in the mesh

```bash
kubectl label namespace bank istio.io/dataplane-mode=ambient
```

This is not the label of the sidecar mode, which is `istio-injection=enabled`.

## 3. Confirm

The nodes need some seconds to take the traffic of the Pods.

```bash
sleep 10
kubectl exec -n bank deploy/web -- curl -s -o /dev/null -w '%{http_code}\n' http://ledger
istioctl ztunnel-config workloads | grep -E 'NAMESPACE|bank'
kubectl logs -n istio-system -l app=ztunnel --tail=20 | grep ledger
```

The request gets a `200`, and the two Pods show `HBONE`: this is the tunnel with mutual TLS. The log has the identity of both sides, in `src.identity` and `dst.identity`.

```bash
kubectl get pods -n bank
```

The Pods still have one container, and their age did not change.

## Good to know

- `ztunnel` knows identities, addresses and ports, but not HTTP. For rules with methods or paths, or to divide the traffic, the namespace also needs a waypoint: `istioctl waypoint apply -n bank --enroll-namespace`. It uses the types of the Gateway API, so install them first.
- `ztunnel` accepts connections from outside the mesh too. A PeerAuthentication with the mode `STRICT` refuses them.
- To take one Pod out of the mesh, give it the label `istio.io/dataplane-mode=none`.
- One cluster can have both modes, each in its own namespaces.

## Read more

- [Istio: Sidecar or ambient?](https://istio.io/latest/docs/overview/dataplane-modes/)
- [Istio: Add workloads to an ambient mesh](https://istio.io/latest/docs/ambient/usage/add-workloads/)
