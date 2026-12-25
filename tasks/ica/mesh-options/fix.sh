#!/bin/bash
set -euo pipefail
cat > /opt/istio/mesh.yaml <<'EOF'
apiVersion: install.istio.io/v1alpha1
kind: IstioOperator
spec:
  profile: minimal
  meshConfig:
    accessLogFile: /dev/stdout
    accessLogEncoding: JSON
    outboundTrafficPolicy:
      mode: REGISTRY_ONLY
    defaultConfig:
      # The application starts only when its proxy is ready.
      holdApplicationUntilProxyStarts: true
  components:
    ingressGateways:
      - name: istio-ingressgateway
        enabled: true
        k8s:
          service:
            type: NodePort
            ports:
              - name: http2
                port: 80
                targetPort: 8080
                nodePort: 30080
  values:
    # Less memory and CPU than usual, so that Istio fits in the lab.
    pilot:
      resources:
        requests:
          cpu: 50m
          memory: 128Mi
    global:
      proxy:
        resources:
          requests:
            cpu: 10m
            memory: 40Mi
EOF
istioctl install -y -f /opt/istio/mesh.yaml < /dev/null
sleep 5
