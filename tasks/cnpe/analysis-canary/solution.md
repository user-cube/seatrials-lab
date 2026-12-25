# Stop a bad release with an automatic test

A Rollout is a Deployment with steps. A step can start a test, and a test that fails takes the release back.

Run every command on `lab-cp`.

## 1. See the Deployment and the test

```bash
kubectl get deployment web -n shop -o yaml
kubectl get analysistemplate answers -n shop -o yaml
```

The test sends 20 requests to a Service. With one error, it fails.

## 2. Replace the Deployment with a Rollout

```bash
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
```

- The template of the Pods is the one of the Deployment. Only `strategy` is new
- After the last step, the release goes to 100% alone
- `canaryService` gets only the Pods of the new version. Without it, the test would mostly see the old one
- `stableService` gets only the Pods of the old version, so the users are not in the test

## 3. Release the version 2

```bash
kubectl patch rollout web -n shop --type json -p '[{"op":"replace","path":"/spec/template/spec/volumes/0/configMap/name","value":"web-2"}]'
sleep 3
kubectl wait rollout/web -n shop --for=jsonpath='{.status.phase}'=Healthy --timeout=180s
kubectl get analysisruns -n shop
```

## 4. Release the version 3

```bash
kubectl patch rollout web -n shop --type json -p '[{"op":"replace","path":"/spec/template/spec/volumes/0/configMap/name","value":"web-3"}]'
kubectl wait rollout/web -n shop --for=jsonpath='{.status.phase}'=Degraded --timeout=180s
sleep 10
kubectl argo rollouts get rollout web -n shop
kubectl get analysisruns -n shop
curl -s $(kubectl get service web -n shop -o jsonpath='{.spec.clusterIP}')
```

The test of the version 3 is `Failed`. The Rollout is `Degraded`, and the answer is `web 2`: this is what we want.

## Good to know

- `Degraded` says that the version you asked for does not run. To make it `Healthy` again, put back the version 2 in the Rollout.
- In a real platform, the test asks Prometheus for the rate of errors. The `provider` can also be a web address.
- Without a mesh or a Gateway, the weight is the number of Pods: 25% of 4 is 1 Pod.
- `workloadRef` in a Rollout uses the template of a Deployment that exists. With it, you do not have to copy the Pods.
- `kubectl argo rollouts get rollout web -n shop --watch` shows the steps as they happen. The plugin also has `promote`, `abort` and `undo`.

## Read more

- [Argo Rollouts: Canary](https://argo-rollouts.readthedocs.io/en/stable/features/canary/)
- [Argo Rollouts: Analysis](https://argo-rollouts.readthedocs.io/en/stable/features/analysis/)
