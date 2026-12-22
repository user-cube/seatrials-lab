#!/bin/bash
# A Pod with two containers. app stops once with an error, and then works. The
# numbers in the logs change each time.
set -euo pipefail
kubectl create namespace bank
kubectl apply -f - <<'EOF'
apiVersion: v1
kind: Pod
metadata:
  name: payments
  namespace: bank
spec:
  containers:
    - name: app
      image: busybox:1.37
      command:
        - sh
        - -c
        - |
          echo "INFO starting payments"
          if [ ! -f /state/started ]; then
            touch /state/started
            echo "INFO connecting to the ledger"
            echo "FATAL ledger refused transaction $(cut -c1-8 /proc/sys/kernel/random/uuid)"
            exit 1
          fi
          echo "INFO ready"
          trap 'exit 0' TERM
          while :; do sleep 1; done
      volumeMounts:
        - name: state
          mountPath: /state
    - name: proxy
      image: busybox:1.37
      command:
        - sh
        - -c
        - |
          for i in $(seq 200); do
            id=$(cut -c1-8 /proc/sys/kernel/random/uuid)
            case $id in
              0*|1*) echo "ERROR request $id timed out" ;;
              *) echo "INFO request $id ok" ;;
            esac
          done
          echo "ERROR upstream closed the connection"
          trap 'exit 0' TERM
          while :; do sleep 1; done
  volumes:
    - name: state
      emptyDir: {}
EOF
for _ in $(seq 90); do
  if kubectl logs payments -n bank -c app --previous 2>/dev/null | grep FATAL > /dev/null; then break; fi
  sleep 2
done
kubectl wait pod/payments -n bank --for=condition=Ready --timeout=60s
kubectl logs payments -n bank -c app --previous | grep FATAL > /dev/null
