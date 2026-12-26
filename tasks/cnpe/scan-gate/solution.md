# Scan each image before the pipeline deploys it

A Task fails when its program ends with a code that is not 0. The next Tasks then do not run, and this is the gate.

Run every command on `lab-cp`.

## 1. See the Pipeline

```bash
kubectl get pipeline release -n ci -o yaml
kubectl get task deploy -n ci -o yaml
```

## 2. Create the Task, and put it in the Pipeline

```bash
kubectl apply -f - <<'EOF'
apiVersion: tekton.dev/v1
kind: Task
metadata:
  name: scan
  namespace: ci
spec:
  params:
    - name: image
  workspaces:
    - name: reports
  steps:
    - name: sbom
      image: aquasec/trivy:0.77.0
      command: [trivy]
      args:
        - image
        - --cache-dir=$(workspaces.reports.path)/cache
        - --format=cyclonedx
        - --output=$(workspaces.reports.path)/sbom.json
        - $(params.image)
    - name: vulnerabilities
      image: aquasec/trivy:0.77.0
      command: [trivy]
      args:
        - image
        - --cache-dir=$(workspaces.reports.path)/cache
        - --scanners=vuln
        - --severity=CRITICAL
        - --exit-code=1
        - $(params.image)
---
apiVersion: tekton.dev/v1
kind: Pipeline
metadata:
  name: release
  namespace: ci
spec:
  params:
    - name: image
  workspaces:
    - name: reports
  tasks:
    - name: scan
      taskRef:
        name: scan
      params:
        - name: image
          value: $(params.image)
      workspaces:
        - name: reports
    - name: deploy
      runAfter: [scan]
      taskRef:
        name: deploy
      params:
        - name: image
          value: $(params.image)
EOF
```

- Without `--exit-code=1`, Trivy only shows the vulnerabilities, and the Task works
- The SBOM is the first step, so it exists also when the scan fails
- `--cache-dir` keeps the database of vulnerabilities in the workspace. The second run does not download it again

## 3. Run it for the bad image

```bash
kubectl create -f - <<'EOF'
apiVersion: tekton.dev/v1
kind: PipelineRun
metadata:
  name: bad
  namespace: ci
spec:
  pipelineRef:
    name: release
  params:
    - name: image
      value: alpine:3.15.0
  taskRunTemplate:
    serviceAccountName: release
  workspaces:
    - name: reports
      persistentVolumeClaim:
        claimName: reports
EOF
kubectl wait pipelinerun/bad -n ci --for=jsonpath='{.status.conditions[0].status}'=False --timeout=600s
tkn pipelinerun describe bad -n ci
kubectl get deployment web -n shop -o jsonpath='{.spec.template.spec.containers[0].image}'
```

`scan` failed, and `deploy` did not run. The Deployment has the old image.

## 4. Run it for the good image

```bash
kubectl create -f - <<'EOF'
apiVersion: tekton.dev/v1
kind: PipelineRun
metadata:
  name: good
  namespace: ci
spec:
  pipelineRef:
    name: release
  params:
    - name: image
      value: alpine:3.23
  taskRunTemplate:
    serviceAccountName: release
  workspaces:
    - name: reports
      persistentVolumeClaim:
        claimName: reports
EOF
kubectl wait pipelinerun/good -n ci --for=jsonpath='{.status.conditions[0].status}'=True --timeout=600s
kubectl rollout status deployment/web -n shop --timeout=120s
```

## Good to know

- `tkn pipelinerun logs bad -n ci` shows the table of Trivy.
- `--ignore-unfixed` leaves out the vulnerabilities that have no correction yet. Without it, a team can be stopped by something it cannot change.
- Somebody can still deploy without the pipeline. An admission policy, which accepts only signed images, closes this door.
- When a new vulnerability appears, the SBOMs that you kept say which images have it.

## Read more

- [Trivy: Container image](https://trivy.dev/docs/latest/guide/target/container_image/)
- [Tekton: Tasks](https://tekton.dev/docs/pipelines/tasks/)
