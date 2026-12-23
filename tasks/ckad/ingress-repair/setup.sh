#!/bin/bash
# Traefik as the Ingress controller, two applications, and an Ingress with three faults: a class that does
# not exist, a port that the Service does not have, and a path that only matches exactly.
set -euo pipefail
kubectl create namespace traefik
kubectl create namespace docs
kubectl apply -f - <<'EOF'
apiVersion: v1
kind: ServiceAccount
metadata:
  name: traefik
  namespace: traefik
---
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: traefik
rules:
  - apiGroups: [""]
    resources: [nodes, services, secrets]
    verbs: [list, watch]
  - apiGroups: [discovery.k8s.io]
    resources: [endpointslices]
    verbs: [list, watch]
  - apiGroups: [networking.k8s.io]
    resources: [ingresses, ingressclasses]
    verbs: [get, list, watch]
---
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRoleBinding
metadata:
  name: traefik
roleRef:
  apiGroup: rbac.authorization.k8s.io
  kind: ClusterRole
  name: traefik
subjects:
  - kind: ServiceAccount
    name: traefik
    namespace: traefik
---
apiVersion: apps/v1
kind: Deployment
metadata:
  name: traefik
  namespace: traefik
spec:
  selector:
    matchLabels:
      app: traefik
  template:
    metadata:
      labels:
        app: traefik
    spec:
      serviceAccountName: traefik
      containers:
        - name: traefik
          image: traefik:v3.8.3
          args:
            - --entryPoints.web.address=:80
            - --entryPoints.websecure.address=:443
            - --entryPoints.websecure.http.tls=true
            - --providers.kubernetesIngress
            - --ping
            - --global.checkNewVersion=false
            - --global.sendAnonymousUsage=false
          ports:
            - name: web
              containerPort: 80
            - name: websecure
              containerPort: 443
          readinessProbe:
            httpGet:
              path: /ping
              port: 8080
---
apiVersion: v1
kind: Service
metadata:
  name: traefik
  namespace: traefik
spec:
  type: NodePort
  selector:
    app: traefik
  ports:
    - name: web
      port: 80
      targetPort: web
      nodePort: 30080
    - name: websecure
      port: 443
      targetPort: websecure
      nodePort: 30443
---
apiVersion: networking.k8s.io/v1
kind: IngressClass
metadata:
  name: traefik
spec:
  controller: traefik.io/ingress-controller
EOF
for app in wiki:8080 files:80; do
  port=${app#*:}
  app=${app%:*}
  kubectl apply -f - <<EOF
apiVersion: v1
kind: ConfigMap
metadata:
  name: $app
  namespace: docs
data:
  default.conf: |
    server {
      listen 80;
      location / { return 200 "$app\n"; }
    }
---
apiVersion: apps/v1
kind: Deployment
metadata:
  name: $app
  namespace: docs
spec:
  selector:
    matchLabels:
      app: $app
  template:
    metadata:
      labels:
        app: $app
    spec:
      containers:
        - name: nginx
          image: nginx:alpine
          volumeMounts:
            - name: conf
              mountPath: /etc/nginx/conf.d
      volumes:
        - name: conf
          configMap:
            name: $app
---
apiVersion: v1
kind: Service
metadata:
  name: $app
  namespace: docs
spec:
  selector:
    app: $app
  ports:
    - port: $port
      targetPort: 80
EOF
done
kubectl rollout status deployment/traefik -n traefik --timeout=180s
kubectl rollout status deployment/wiki -n docs --timeout=180s
kubectl rollout status deployment/files -n docs --timeout=180s
kubectl apply -f - <<'EOF'
apiVersion: networking.k8s.io/v1
kind: Ingress
metadata:
  name: wiki
  namespace: docs
spec:
  ingressClassName: nginx
  rules:
    - host: wiki.example.com
      http:
        paths:
          - path: /files
            pathType: Exact
            backend:
              service:
                name: files
                port:
                  number: 80
          - path: /
            pathType: Prefix
            backend:
              service:
                name: wiki
                port:
                  number: 80
EOF
