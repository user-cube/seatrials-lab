#!/bin/bash
# Three applications that look the same. Which one reads /etc/shadow changes each time.
set -euo pipefail
kubectl create namespace prod
mapfile -t names < <(shuf -e api cache report)
for name in api cache report; do
  file=/etc/hostname
  if [ "$name" = "${names[0]}" ]; then file=/etc/shadow; fi
  job=$(echo "while true; do cat $file > /dev/null; sleep 10; done" | base64 -w0)
  kubectl apply -f - <<EOF
apiVersion: apps/v1
kind: Deployment
metadata:
  name: $name
  namespace: prod
spec:
  selector:
    matchLabels:
      app: $name
  template:
    metadata:
      labels:
        app: $name
    spec:
      terminationGracePeriodSeconds: 1
      containers:
        - name: app
          image: busybox:1.37
          env:
            - name: JOB
              value: $job
          command: [sh, -c, 'echo "\$JOB" | base64 -d | sh']
EOF
done
for name in api cache report; do kubectl rollout status deployment/$name -n prod --timeout=120s; done
