# Repair three applications that Argo CD can not deploy

The two words of Argo CD say where to look. The sync is about Git and the objects, and the health is about the Pods.

Run every command on `lab-cp`.

## 1. See the three

```bash
kubectl get applications -n argocd
kubectl get applications -n argocd -o json | jq -r '.items[] | "\(.metadata.name): \([.status.conditions[]?.message, .status.operationState.message?] | map(select(.)) | join(" | "))"' | cut -c1-300
```

- `cart` is `Unknown`: the folder `carts` does not exist
- `catalog` is `Synced`, but not `Healthy`: the objects are in the cluster, and the Pod does not start
- `reports` is `OutOfSync`: the project `shop` does not allow a CronJob

## 2. Correct the folder of cart

```bash
kubectl patch application cart -n argocd --type merge -p '{"spec":{"source":{"path":"cart"}}}'
```

## 3. Correct the image of catalog, in Git

```bash
kubectl get pods -n shop
git clone http://git.platform/shop.git
cd shop
sed -i 's/nginx:alpine-current/nginx:alpine/' catalog/app.yaml
git commit -am 'Use an image that exists'
git push
cd ..
```

The Pod says `ErrImagePull` or `ImagePullBackOff`. A change with `kubectl set image` does not help: Argo CD puts back what is in Git.

## 4. Allow the CronJob in the project

```bash
kubectl patch appproject shop -n argocd --type json -p '[{"op":"add","path":"/spec/namespaceResourceWhitelist/-","value":{"group":"batch","kind":"CronJob"}}]'
```

Add only the kind that is missing. With `*`, the team could also create other things, such as a RoleBinding.

## 5. Confirm

```bash
sleep 30
for a in cart catalog reports; do
  kubectl wait application/$a -n argocd --for=jsonpath='{.status.sync.status}'=Synced --timeout=180s
  kubectl wait application/$a -n argocd --for=jsonpath='{.status.health.status}'=Healthy --timeout=180s
done
kubectl get deployments,cronjobs -n shop
```

## Good to know

- `kubectl describe application cart -n argocd` shows the same messages, and the events.
- `Progressing` for many minutes becomes `Degraded`, when the Deployment passes its `progressDeadlineSeconds`.
- An AppProject is a limit for a team: which repositories, which namespaces and which kinds.
- After an incident, ask which test in the pull request could find the problem. A wrong image name is easy to find before the merge.

## Read more

- [Argo CD: Projects](https://argo-cd.readthedocs.io/en/stable/user-guide/projects/)
- [Argo CD: Resource Health](https://argo-cd.readthedocs.io/en/stable/operator-manual/health/)
