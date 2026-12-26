#!/bin/bash
set -euo pipefail
kubectl apply -f - <<'EOF'
apiVersion: apiextensions.k8s.io/v1
kind: CustomResourceDefinition
metadata:
  name: webservices.platform.example.com
spec:
  group: platform.example.com
  scope: Namespaced
  names:
    plural: webservices
    singular: webservice
    kind: WebService
    shortNames: [ws]
  versions:
    - name: v1alpha1
      served: true
      storage: true
      subresources:
        status: {}
      additionalPrinterColumns:
        - name: Tier
          type: string
          jsonPath: .spec.tier
        - name: Replicas
          type: integer
          jsonPath: .spec.replicas
      schema:
        openAPIV3Schema:
          type: object
          required: [spec]
          properties:
            spec:
              type: object
              required: [image]
              properties:
                image:
                  type: string
                tier:
                  type: string
                  enum: [basic, gold]
                  default: basic
                replicas:
                  type: integer
                  minimum: 1
                  maximum: 5
                  default: 1
              x-kubernetes-validations:
                - rule: self.tier != 'gold' || self.replicas >= 2
                  message: A service of the tier gold needs 2 replicas or more
            status:
              type: object
              properties:
                address:
                  type: string
EOF
kubectl wait --for=condition=Established crd/webservices.platform.example.com --timeout=60s
sleep 3
kubectl apply -f - <<'EOF'
apiVersion: platform.example.com/v1alpha1
kind: WebService
metadata:
  name: cart
  namespace: shop
spec:
  image: nginx:alpine
  tier: gold
  replicas: 2
EOF
