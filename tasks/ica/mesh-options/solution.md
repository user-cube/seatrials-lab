# Change the settings of an Istio installation

The file has two kinds of settings. `meshConfig` is how the mesh behaves, and `components` is which parts run, and how. `istioctl install` compares the file with the cluster, and changes only what is different.

Run every command on `lab-cp`.

## 1. Look at the file

```bash
cat /opt/istio/mesh.yaml
```

The profile `minimal` has only `istiod`. That is why there is no ingress gateway.

## 2. Change the file

```bash
vi /opt/istio/mesh.yaml
```

```yaml
apiVersion: install.istio.io/v1alpha1
kind: IstioOperator
spec:
  profile: minimal
  meshConfig:
    accessLogFile: /dev/stdout
    accessLogEncoding: JSON
    outboundTrafficPolicy:
      mode: REGISTRY_ONLY
    defaultConfig:
      # The application starts only when its proxy is ready.
      holdApplicationUntilProxyStarts: true
  components:
    ingressGateways:
      - name: istio-ingressgateway
        enabled: true
        k8s:
          service:
            type: NodePort
            ports:
              - name: http2
                port: 80
                targetPort: 8080
                nodePort: 30080
  values:
    # Less memory and CPU than usual, so that Istio fits in the lab.
    pilot:
      resources:
        requests:
          cpu: 50m
          memory: 128Mi
    global:
      proxy:
        resources:
          requests:
            cpu: 10m
            memory: 40Mi
```

- `accessLogFile` turns the log on, and `accessLogEncoding` chooses its format
- `REGISTRY_ONLY` refuses every address that is not in a Service or in a ServiceEntry. The default is `ALLOW_ANY`
- The gateway receives the port `80` on `8080`, because it does not run as root

## 3. Install again

```bash
istioctl install -y -f /opt/istio/mesh.yaml
```

Give the whole file each time. A setting that is not in the file goes back to its default.

## 4. Confirm

```bash
curl -s -o /dev/null -w '%{http_code}\n' http://lab-cp:30080
kubectl logs -n shop deploy/web -c istio-proxy --tail=1
kubectl exec -n shop deploy/web -c nginx -- curl -sk -m 5 https://10.110.0.11:6443/version
```

The first command shows `200`, and the log has a line in JSON. The last one fails: `10.110.0.11` is the API server, and Istio does not know that address.

## Good to know

- `kubectl get configmap istio -n istio-system -o yaml` shows the settings that the mesh uses now.
- The proxies receive the log and the outbound policy without a restart. What is in `defaultConfig` needs new Pods.
- `istioctl manifest generate -f <file>` shows the objects without installing them. Compare two files with `istioctl manifest generate` and `diff`.
- To change one thing only, `--set meshConfig.accessLogFile=/dev/stdout` does the same as the file. A file is better: you can keep it in Git, and use it again in the next upgrade.
- To let the Pods use an address outside, create a ServiceEntry for it.

## Read more

- [Istio: Customizing the installation configuration](https://istio.io/latest/docs/setup/additional-setup/customize-installation/)
- [Istio: Global Mesh Options](https://istio.io/latest/docs/reference/config/istio.mesh.v1alpha1/)
