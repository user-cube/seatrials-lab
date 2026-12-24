#!/bin/bash
# The two folders are already volumes of the API server.
set -euo pipefail
for ns in prod dev; do
  kubectl create namespace $ns
  kubectl create deployment web -n $ns --image=nginx:alpine
  kubectl create secret generic db -n $ns --from-literal=word=orange
done
mkdir -p /etc/kubernetes/audit /var/log/kubernetes/audit
cat > /etc/kubernetes/audit/policy.yaml <<'EOF'
apiVersion: audit.k8s.io/v1
kind: Policy
rules:
  - level: None
EOF
file=/etc/kubernetes/manifests/kube-apiserver.yaml
new=$(sed -e 's#^    volumeMounts:$#&\n    - mountPath: /etc/kubernetes/audit\n      name: audit-policy\n      readOnly: true\n    - mountPath: /var/log/kubernetes/audit\n      name: audit-log#' \
  -e 's#^  volumes:$#&\n  - hostPath:\n      path: /etc/kubernetes/audit\n      type: Directory\n    name: audit-policy\n  - hostPath:\n      path: /var/log/kubernetes/audit\n      type: Directory\n    name: audit-log#' $file)
[ "$(grep -c 'name: audit-' <<< "$new")" = 4 ]
before=$(crictl ps -q --name kube-apiserver)
echo "$new" > $file
for _ in $(seq 60); do
  now=$(crictl ps -q --name kube-apiserver)
  if [ -n "$now" ] && [ "$now" != "$before" ] && [ "$(kubectl get --raw /readyz 2> /dev/null)" = ok ]; then exit 0; fi
  sleep 2
done
echo "the API server did not start again" >&2
exit 1
