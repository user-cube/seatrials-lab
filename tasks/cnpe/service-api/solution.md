# Design an API for the web services of the teams

A CustomResourceDefinition adds a type to the API of Kubernetes. Its schema decides what a team can write, so mistakes stop at `kubectl apply`.

Run every command on `lab-cp`.

## 1. Create the type

```bash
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
```

- The name must be the plural, a point and the group
- `default` fills a field that is missing. Then the other rules run, so `self.tier` and `self.replicas` always exist in the rule of `gold`
- `x-kubernetes-validations` has rules in CEL. Use it when a rule needs more than one field
- With `subresources.status`, a normal write ignores `status`, and only the controller changes it

## 2. Create the object

```bash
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
kubectl get ws -n shop
```

## 3. Try something wrong

```bash
kubectl patch ws cart -n shop --type merge -p '{"spec":{"replicas":1}}'
kubectl patch ws cart -n shop --type merge -p '{"spec":{"tier":"silver"}}'
```

The API refuses the two, and says why.

## Good to know

- `kubectl explain ws.spec` shows the fields, with the `description` of each one if the schema has it.
- Without a controller, the object is only data. Nothing runs because of it.
- A field that is not in the schema is deleted without an error. `kubectl apply` shows a warning.
- `self == oldSelf` in a rule makes a field that nobody can change later.
- If you delete the CustomResourceDefinition, all of its objects are deleted too.

## Read more

- [Kubernetes: Extend the API with CustomResourceDefinitions](https://kubernetes.io/docs/tasks/extend-kubernetes/custom-resources/custom-resource-definitions/)
- [Kubernetes: CEL](https://kubernetes.io/docs/reference/using-api/cel/)
