#!/bin/bash
set -euo pipefail
kubectl apply -f - <<'EOF'
apiVersion: admissionregistration.k8s.io/v1
kind: ValidatingWebhookConfiguration
metadata:
  name: tidepool-policy
webhooks:
  - name: pods.policy.example.com
    admissionReviewVersions: [v1]
    sideEffects: None
    failurePolicy: Fail
    timeoutSeconds: 3
    namespaceSelector:
      matchLabels: { kubernetes.io/metadata.name: tidepool }
    rules:
      - { apiGroups: [""], apiVersions: [v1], operations: [CREATE], resources: [pods] }
    clientConfig:
      service: { namespace: policy, name: policy-server, path: /validate }
EOF
sleep 5
app
