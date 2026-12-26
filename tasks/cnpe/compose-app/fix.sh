#!/bin/bash
set -euo pipefail
kubectl apply -f - <<'EOF'
apiVersion: apiextensions.crossplane.io/v1
kind: Composition
metadata:
  name: webapps
spec:
  compositeTypeRef:
    apiVersion: platform.example.com/v1
    kind: WebApp
  mode: Pipeline
  pipeline:
    - step: resources
      functionRef:
        name: patch-and-transform
      input:
        apiVersion: pt.fn.crossplane.io/v1beta1
        kind: Resources
        resources:
          - name: deployment
            base:
              apiVersion: apps/v1
              kind: Deployment
              spec:
                template:
                  spec:
                    containers:
                      - name: web
                        ports:
                          - containerPort: 80
            patches:
              - fromFieldPath: metadata.name
                toFieldPath: metadata.name
              - fromFieldPath: metadata.name
                toFieldPath: spec.selector.matchLabels.app
              - fromFieldPath: metadata.name
                toFieldPath: spec.template.metadata.labels.app
              - fromFieldPath: spec.image
                toFieldPath: spec.template.spec.containers[0].image
              - fromFieldPath: spec.size
                toFieldPath: spec.replicas
                transforms:
                  - type: map
                    map:
                      small: 1
                      large: 3
          - name: service
            base:
              apiVersion: v1
              kind: Service
              spec:
                ports:
                  - port: 80
            patches:
              - fromFieldPath: metadata.name
                toFieldPath: metadata.name
              - fromFieldPath: metadata.name
                toFieldPath: spec.selector.app
              - type: ToCompositeFieldPath
                fromFieldPath: spec.clusterIP
                toFieldPath: status.address
    - step: ready
      functionRef:
        name: auto-ready
EOF
kubectl apply -f - <<'EOF'
apiVersion: platform.example.com/v1
kind: WebApp
metadata:
  name: cart
  namespace: shop
spec:
  image: nginx:alpine
---
apiVersion: platform.example.com/v1
kind: WebApp
metadata:
  name: catalog
  namespace: shop
spec:
  image: nginx:alpine
  size: large
EOF
kubectl wait webapp --all -n shop --for=condition=Ready --timeout=180s
