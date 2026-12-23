#!/bin/bash
set -euo pipefail
kubectl apply -f - <<'EOF'
apiVersion: batch/v1
kind: Job
metadata:
  name: render
  namespace: studio
spec:
  completions: 6
  parallelism: 3
  completionMode: Indexed
  template:
    spec:
      restartPolicy: Never
      containers:
        - name: render
          image: busybox:1.37
          command: ["sh", "-c", "echo frame $JOB_COMPLETION_INDEX; sleep 5"]
EOF
kubectl wait job/render -n studio --for=condition=Complete --timeout=120s
