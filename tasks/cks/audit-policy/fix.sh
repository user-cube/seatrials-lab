#!/bin/bash
set -euo pipefail
cat > /etc/kubernetes/audit/policy.yaml <<'EOF'
apiVersion: audit.k8s.io/v1
kind: Policy
rules:
  - level: Metadata
    resources:
      - group: ""
        resources: [secrets]
  - level: Request
    verbs: [create, update, patch, delete]
    namespaces: [prod]
    resources:
      - group: apps
        resources: [deployments]
  - level: None
EOF
file=/etc/kubernetes/manifests/kube-apiserver.yaml
new=$(sed 's#^    - --allow-privileged=true#    - --audit-policy-file=/etc/kubernetes/audit/policy.yaml\n    - --audit-log-path=/var/log/kubernetes/audit/audit.log\n    - --audit-log-maxage=7\n    - --audit-log-maxbackup=2\n&#' $file)
grep -q audit-policy-file <<< "$new"
echo "$new" > $file
for _ in $(seq 60); do
  if pgrep -af kube-apiserver | grep audit-policy-file > /dev/null &&
    [ "$(kubectl get --raw /readyz 2> /dev/null)" = ok ]; then exit 0; fi
  sleep 2
done
exit 1
