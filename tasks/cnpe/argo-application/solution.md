# Deploy an application from Git with Argo CD

An Application says what to read, and where to put it. With an automatic sync, a commit is all that you need to change the cluster.

Run every command on `lab-cp`.

## 1. Change the number of replicas in Git

```bash
git clone http://git.platform/shop.git
cd shop
sed -i 's/replicas: 2/replicas: 3/' deploy/web.yaml
git commit -am 'Run 3 replicas of web'
git push
cd ..
```

## 2. Create the Application

```bash
kubectl apply -f - <<'EOF'
apiVersion: argoproj.io/v1alpha1
kind: Application
metadata:
  name: shop
  namespace: argocd
spec:
  project: default
  source:
    repoURL: http://git.platform/shop.git
    targetRevision: main
    path: deploy
  destination:
    server: https://kubernetes.default.svc
    namespace: shop
  syncPolicy:
    automated:
      prune: true
      selfHeal: true
    syncOptions:
      - CreateNamespace=true
EOF
```

- `source` is the repository, the branch and the folder. `destination` is the cluster and the namespace
- `automated` applies each commit. `prune` also deletes what is no longer in Git
- `selfHeal` undoes the changes by hand. Without it, Argo CD only says `OutOfSync`
- `CreateNamespace=true` creates the namespace `shop`

## 3. Confirm

```bash
kubectl wait application/shop -n argocd --for=jsonpath='{.status.health.status}'=Healthy --timeout=120s
kubectl get application shop -n argocd
kubectl scale deployment web -n shop --replicas=1
sleep 15
kubectl get deployment web -n shop
```

The Application is `Synced` and `Healthy`. The Deployment has 3 replicas again: Argo CD undid the change.

## Good to know

- The Application is in the namespace of Argo CD, and not in the one of the application.
- Argo CD looks at Git every 3 minutes by default. To ask now: `kubectl annotate application shop -n argocd argocd.argoproj.io/refresh=normal`.
- `Synced` says that the cluster is the same as Git. `Healthy` says that the application works. You can have one without the other.
- When you delete an Application, its resources stay, except if it has the finalizer `resources-finalizer.argocd.argoproj.io`.

## Read more

- [Argo CD: Declarative Setup](https://argo-cd.readthedocs.io/en/stable/operator-manual/declarative-setup/)
- [Argo CD: Automated Sync Policy](https://argo-cd.readthedocs.io/en/stable/user-guide/auto_sync/)
