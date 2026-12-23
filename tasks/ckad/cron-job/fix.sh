#!/bin/bash
set -euo pipefail
kubectl apply -f - <<'EOF'
apiVersion: batch/v1
kind: CronJob
metadata:
  name: cleanup
  namespace: jobs
spec:
  schedule: "*/15 * * * *"
  concurrencyPolicy: Forbid
  jobTemplate:
    spec:
      activeDeadlineSeconds: 60
      backoffLimit: 2
      template:
        spec:
          restartPolicy: Never
          containers:
            - name: cleanup
              image: busybox:1.37
              command: ["echo", "cleaned"]
EOF
kubectl create job cleanup-now -n jobs --from=cronjob/cleanup
kubectl wait job/cleanup-now -n jobs --for=condition=Complete --timeout=60s
