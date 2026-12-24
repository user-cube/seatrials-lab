# Count the refused packets in Prometheus

Hubble sees every packet that Cilium accepts or refuses. It can count them as metrics for Prometheus, but each metric is off until you ask for it.

Run every command on `lab-cp`.

## 1. See how it is now

```bash
kubectl get networkpolicy,pods -n data
kubectl get pods -A
kubectl get service hubble-metrics -n kube-system
```

The Service `hubble-metrics` does not exist yet.

## 2. Turn on the metric

```bash
cilium upgrade --version 1.20.6 --reuse-values \
  --set-string 'hubble.metrics.enabled={drop:labelsContext=source_namespace\,destination_namespace}'
```

- `drop` counts the refused packets
- `labelsContext` says which labels the metric has. Without it, you do not know where the packets come from
- The `\,` keeps the comma as part of the value

A Pod of Cilium reads its configuration only when it starts, so restart them and wait:

```bash
kubectl rollout restart daemonset cilium -n kube-system
kubectl rollout status daemonset cilium -n kube-system
```

## 3. Ask Prometheus

The new Service has the annotation `prometheus.io/scrape`, so Prometheus finds it alone. Wait some seconds for the first numbers:

```bash
sleep 40
curl -s http://10.110.0.11:30090/api/v1/query --data-urlencode 'query=sum by (source_namespace) (hubble_drop_total{destination_namespace="data"})' | jq -c '.data.result[]'
```

One namespace has many more than the others. Write its name:

```bash
curl -s http://10.110.0.11:30090/api/v1/query --data-urlencode 'query=topk(1, sum by (source_namespace) (hubble_drop_total{destination_namespace="data"}))' | jq -r '.data.result[].metric.source_namespace' | sudo tee /opt/namespace.txt
```

## Good to know

- Other metrics are `dns`, `tcp`, `flow`, `port-distribution` and `httpV2`. `dns` and `httpV2` need a policy that reads that traffic.
- Each label makes more series. The name of the Pod as a label can be too much for Prometheus in a large cluster.
- The metrics of Hubble are about the traffic. The ones of Cilium itself, with `prometheus.enabled`, are about its health.
- For an alert, use the speed and not the total: `sum by (source_namespace) (rate(hubble_drop_total[5m]))`.

## Read more

- [Cilium: Monitoring and Metrics](https://docs.cilium.io/en/stable/observability/metrics/)
- [Prometheus: Querying](https://prometheus.io/docs/prometheus/latest/querying/basics/)
