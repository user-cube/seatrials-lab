# Measure two services and alert on their errors

With the Prometheus Operator, you do not change the configuration of Prometheus. You create objects, and the Prometheus takes the ones that its selectors match.

Run every command on `lab-cp`.

## 1. See what the Prometheus accepts, and the Services

```bash
kubectl get prometheus main -n monitoring -o yaml | grep -A3 -E 'Selector'
kubectl get services -n shop --show-labels
kubectl get service orders -n shop -o jsonpath='{.spec.ports}'
```

The Prometheus takes only objects with the label `prometheus: main`. The two Services have the label `team: shop`, and their port has the name `metrics`.

## 2. Create the ServiceMonitor

```bash
kubectl apply -f - <<'EOF'
apiVersion: monitoring.coreos.com/v1
kind: ServiceMonitor
metadata:
  name: shop
  namespace: shop
  labels:
    prometheus: main
spec:
  selector:
    matchLabels:
      team: shop
  endpoints:
    - port: metrics
      interval: 5s
EOF
```

`port` is the name of the port in the Service, and not its number.

## 3. Create the alert

```bash
kubectl apply -f - <<'EOF'
apiVersion: monitoring.coreos.com/v1
kind: PrometheusRule
metadata:
  name: shop
  namespace: shop
  labels:
    prometheus: main
spec:
  groups:
    - name: shop
      rules:
        - alert: TooManyErrors
          expr: |
            sum by (service) (rate(http_requests_total{namespace="shop", code=~"5.."}[1m]))
              / sum by (service) (rate(http_requests_total{namespace="shop"}[1m])) > 0.05
          for: 30s
          labels:
            severity: page
          annotations:
            summary: The service {{ $labels.service }} has {{ $value | humanizePercentage }} of errors
EOF
```

- `rate` gives the requests for each second. The errors divided by all the requests is the part that fails
- `sum by (service)` gives one number for each service, and keeps this label in the alert
- With `for: 30s`, a short problem does not wake anybody up

## 4. Confirm

```bash
sleep 120
curl -s http://localhost:30090/api/v1/targets | jq -r '.data.activeTargets[] | "\(.labels.service) \(.health)"'
curl -s http://localhost:30090/api/v1/alerts | jq -r '.data.alerts[] | "\(.state) \(.annotations.summary)"'
```

The two services are `up`, and one alert is `firing`. Prometheus needs about 2 minutes: 1 to see the new files, and 1 for the numbers and the wait.

## Good to know

- Nothing appears in the targets: compare the labels of the ServiceMonitor with the selector of the Prometheus, and then its selector with the labels of the Service.
- An alert is `pending` during the time of `for`, and then `firing`.
- Prometheus only decides that there is an alert. Alertmanager sends the message, and uses `severity` to choose to whom.
- Alert on what the users feel, such as errors and slow answers, and not on each high CPU.

## Read more

- [Prometheus Operator: Getting started](https://prometheus-operator.dev/docs/developer/getting-started/)
- [Prometheus: Alerting rules](https://prometheus.io/docs/prometheus/latest/configuration/alerting_rules/)
