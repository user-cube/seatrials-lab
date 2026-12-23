#!/bin/bash
# A Pod with an image that has only one program. The number changes each time, and it is in no manifest:
# this script writes it in the volume while the init container waits.
set -euo pipefail
kubectl create namespace ops
kubectl apply -f - <<'EOF'
apiVersion: v1
kind: Pod
metadata:
  name: tracker
  namespace: ops
spec:
  terminationGracePeriodSeconds: 1
  initContainers:
    - name: prepare
      image: busybox:1.37
      command: ["sh", "-c", "until [ -s /data/ticket ]; do sleep 1; done"]
      volumeMounts:
        - name: data
          mountPath: /data
  containers:
    - name: tracker
      image: registry.k8s.io/kubectl:v1.37.0
      args: ["proxy", "--port=8001"]
      volumeMounts:
        - name: data
          mountPath: /data
  volumes:
    - name: data
      emptyDir: {}
EOF
kubectl wait pod/tracker -n ops --for=jsonpath='{.status.initContainerStatuses[0].state.running.startedAt}' --timeout=120s
ticket=$((RANDOM % 9000 + 1000))
kubectl exec -n ops tracker -c prepare -- sh -c "echo $ticket > /data/ticket.new && mv /data/ticket.new /data/ticket"
kubectl wait pod/tracker -n ops --for=condition=Ready --timeout=120s
# The checks compare with these.
mkdir -p /var/lib/seatrials-task
echo "$ticket" | sha256sum | cut -d' ' -f1 > /var/lib/seatrials-task/ticket
kubectl get pod tracker -n ops -o jsonpath='{.metadata.uid}' > /var/lib/seatrials-task/pod
