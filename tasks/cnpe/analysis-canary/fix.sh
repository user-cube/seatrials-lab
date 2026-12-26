#!/bin/bash
set -euo pipefail
kubectl delete deployment web -n shop
kubectl apply -f - <<'EOF'
apiVersion: argoproj.io/v1alpha1
kind: Rollout
metadata:
  name: web
  namespace: shop
spec:
  replicas: 4
  selector:
    matchLabels:
      app: web
  strategy:
    canary:
      stableService: web
      canaryService: web-canary
      steps:
        - setWeight: 25
        - analysis:
            templates:
              - templateName: answers
            args:
              - name: service
                value: web-canary
  template:
    metadata:
      labels:
        app: web
    spec:
      containers:
        - name: nginx
          image: nginx:alpine
          ports:
            - containerPort: 80
          readinessProbe:
            httpGet:
              path: /ready
              port: 80
            periodSeconds: 2
          volumeMounts:
            - name: conf
              mountPath: /etc/nginx/conf.d
      volumes:
        - name: conf
          configMap:
            name: web-1
EOF
kubectl wait rollout/web -n shop --for=jsonpath='{.status.phase}'=Healthy --timeout=180s
kubectl patch rollout web -n shop --type json -p '[{"op":"replace","path":"/spec/template/spec/volumes/0/configMap/name","value":"web-2"}]'
sleep 3
kubectl wait rollout/web -n shop --for=jsonpath='{.status.phase}'=Healthy --timeout=180s
kubectl patch rollout web -n shop --type json -p '[{"op":"replace","path":"/spec/template/spec/volumes/0/configMap/name","value":"web-3"}]'
kubectl wait rollout/web -n shop --for=jsonpath='{.status.phase}'=Degraded --timeout=180s
kubectl wait rollout/web -n shop --for=jsonpath='{.status.availableReplicas}'=4 --timeout=180s
sleep 5
