# Calculate the DORA metrics of three teams

A recording rule calculates a query all the time, and saves the result as a new metric. A dashboard then reads one number, and not thousands.

Run every command on `lab-cp`.

## 1. Look at the numbers

```bash
curl -s -G http://localhost:30090/api/v1/query --data-urlencode 'query=deployments_total' | jq -c '.data.result[].metric'
```

There are other labels too, such as `pod` and `instance`. `sum by (team)` leaves only the one that we want.

## 2. Create the rules

```bash
kubectl apply -f - <<'EOF'
apiVersion: monitoring.coreos.com/v1
kind: PrometheusRule
metadata:
  name: delivery
  namespace: delivery
  labels:
    prometheus: main
spec:
  groups:
    - name: delivery
      rules:
        - record: team:deployments:rate5m
          expr: sum by (team) (rate(deployments_total[5m]))
        - record: team:change_fail:ratio_rate5m
          expr: |
            sum by (team) (rate(deployments_total{result="failure"}[5m]))
              / sum by (team) (rate(deployments_total[5m]))
        - record: team:change_lead_time_seconds:mean5m
          expr: |
            sum by (team) (rate(deployment_lead_time_seconds_sum[5m]))
              / sum by (team) (rate(deployment_lead_time_seconds_count[5m]))
EOF
```

- The metrics are counters, which only go up. `rate` gives how fast
- The change fail rate is the failures divided by all the deployments
- The mean is the sum divided by the count, each one with `rate`

## 3. Find the team

```bash
sleep 90
curl -s -G http://localhost:30090/api/v1/query --data-urlencode 'query=topk(1, team:change_fail:ratio_rate5m)' |
  jq -r '.data.result[0].metric.team' | sudo tee /opt/worst-team.txt
```

Prometheus needs about 1 minute to see a new rule.

## Good to know

- The names follow a rule: the labels that stay, the metric, and the operation, with `:` between them.
- Do not look at the number of failures alone. A team with many more deployments can have more failures and a better rate.
- Use DORA metrics to see how a team changes over time, and not to compare people.
- `promtool check rules <file>` finds a mistake in a rule before Prometheus does.

## Read more

- [Prometheus: Recording rules](https://prometheus.io/docs/practices/rules/)
- [DORA: Software delivery metrics](https://dora.dev/guides/dora-metrics/)
