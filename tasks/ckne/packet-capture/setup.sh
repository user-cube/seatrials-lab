#!/bin/bash
# Five applications that look the same. Which one sends the packets, and the port, change each time.
set -euo pipefail
kubectl create namespace apps
kubectl create deployment web -n apps --image=nginx:alpine
kubectl expose deployment web -n apps --port=80
mapfile -t names < <(shuf -e api cache mail report search)
port=$((20000 + RANDOM % 10000))
for name in api cache mail report search; do
  job='while true; do wget -qO /dev/null http://web; sleep 3; done'
  if [ "$name" = "${names[0]}" ]; then
    job="while true; do wget -qO /dev/null http://web; echo status | nc -u -w 1 10.110.0.11 $port; sleep 2; done"
  fi
  kubectl apply -f - <<EOF
apiVersion: apps/v1
kind: Deployment
metadata:
  name: $name
  namespace: apps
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
              value: $(base64 -w0 <<< "$job")
          command: [sh, -c, 'echo "\$JOB" | base64 -d | sh']
EOF
done
for name in web api cache mail report search; do kubectl rollout status deployment/$name -n apps --timeout=120s; done
