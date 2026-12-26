# Create an Application for each environment

An ApplicationSet has a generator, which gives a list, and a template. Argo CD creates an Application for each item of the list.

Run every command on `lab-cp`.

## 1. Create the ApplicationSet

```bash
kubectl apply -f - <<'EOF'
apiVersion: argoproj.io/v1alpha1
kind: ApplicationSet
metadata:
  name: shop
  namespace: argocd
spec:
  goTemplate: true
  goTemplateOptions: [missingkey=error]
  generators:
    - git:
        repoURL: http://git.platform/shop.git
        revision: main
        requeueAfterSeconds: 20
        directories:
          - path: environments/*
  template:
    metadata:
      name: shop-{{ .path.basename }}
    spec:
      project: default
      source:
        repoURL: http://git.platform/shop.git
        targetRevision: main
        path: '{{ .path.path }}'
      destination:
        server: https://kubernetes.default.svc
        namespace: shop-{{ .path.basename }}
      syncPolicy:
        automated:
          prune: true
          selfHeal: true
        syncOptions:
          - CreateNamespace=true
EOF
```

- The generator `git` with `directories` gives each folder that matches `environments/*`
- `.path.basename` is the name of the folder, such as `dev`. `.path.path` is all of it, such as `environments/dev`
- `requeueAfterSeconds` says how often it looks for new folders. The default is 3 minutes

## 2. Add the environment

```bash
git clone http://git.platform/shop.git
cd shop
cp -R environments/dev environments/test
git add environments/test
git commit -m 'Add the environment test'
git push
cd ..
```

## 3. Confirm

```bash
sleep 45
kubectl get applications -n argocd
kubectl wait application --all -n argocd --for=jsonpath='{.status.health.status}'=Healthy --timeout=180s
kubectl get deployments -A -l '!k8s-app' | grep shop-
```

There are four Applications, `Synced` and `Healthy`. `production` has 2 replicas, and the others 1.

## Good to know

- Other generators: `list` has the items in the object, `clusters` gives each cluster that Argo CD knows, and `matrix` combines two of them.
- When a folder goes away, its Application goes away too, with its resources. `spec.syncPolicy.preserveResourcesOnDeletion` keeps the resources.
- Without `goTemplate: true`, the template uses the old form: `{{path.basename}}`.
- Each Application is still a normal one. A change in it by hand is lost: change the ApplicationSet.

## Read more

- [Argo CD: Git Generator](https://argo-cd.readthedocs.io/en/stable/operator-manual/applicationset/Generators-Git/)
- [Argo CD: Go Template](https://argo-cd.readthedocs.io/en/stable/operator-manual/applicationset/GoTemplate/)
