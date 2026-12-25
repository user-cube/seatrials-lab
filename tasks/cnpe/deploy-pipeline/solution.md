# Connect three steps in a pipeline with Tekton

A Pipeline connects Tasks, and a PipelineRun starts it. The order comes from `runAfter`, and the files go from one to the next in a workspace.

Run every command on `lab-cp`.

## 1. Read the Tasks

```bash
kubectl get tasks -n ci
kubectl get task clone -n ci -o yaml
kubectl get task deploy -n ci -o yaml
```

`clone` has the parameter `branch`, and all of them have the workspace `source`. The command of `deploy` is `kubectl replace`, which needs the verbs `get` and `update`.

## 2. Create the Pipeline

```bash
kubectl apply -f - <<'EOF'
apiVersion: tekton.dev/v1
kind: Pipeline
metadata:
  name: release
  namespace: ci
spec:
  params:
    - name: branch
      default: main
  workspaces:
    - name: source
  tasks:
    - name: clone
      taskRef:
        name: clone
      params:
        - name: branch
          value: $(params.branch)
      workspaces:
        - name: source
    - name: test
      runAfter: [clone]
      taskRef:
        name: test
      workspaces:
        - name: source
    - name: deploy
      runAfter: [test]
      taskRef:
        name: deploy
      workspaces:
        - name: source
EOF
```

Without `runAfter`, the three Tasks start at the same time. `- name: source` alone is enough when the workspace has the same name in the Pipeline and in the Task.

## 3. Give the permissions to the ServiceAccount

```bash
kubectl apply -f - <<'EOF'
apiVersion: rbac.authorization.k8s.io/v1
kind: Role
metadata:
  name: release
  namespace: shop
rules:
  - apiGroups: [""]
    resources: [configmaps]
    resourceNames: [page]
    verbs: [get, update]
---
apiVersion: rbac.authorization.k8s.io/v1
kind: RoleBinding
metadata:
  name: release
  namespace: shop
roleRef:
  apiGroup: rbac.authorization.k8s.io
  kind: Role
  name: release
subjects:
  - kind: ServiceAccount
    name: release
    namespace: ci
EOF
```

## 4. Run it for main

```bash
kubectl create -f - <<'EOF'
apiVersion: tekton.dev/v1
kind: PipelineRun
metadata:
  generateName: release-
  namespace: ci
spec:
  pipelineRef:
    name: release
  params:
    - name: branch
      value: main
  taskRunTemplate:
    serviceAccountName: release
  workspaces:
    - name: source
      persistentVolumeClaim:
        claimName: source
EOF
kubectl wait pipelinerun --all -n ci --for=jsonpath='{.status.conditions[0].status}'=True --timeout=240s
kubectl get configmap page -n shop -o jsonpath='{.data.index\.html}'
```

Use `create`, and not `apply`: `generateName` gives a new name to each run.

## 5. Run it for broken

```bash
tkn pipeline start release -n ci -p branch=broken -s release -w name=source,claimName=source
sleep 45
tkn pipelinerun list -n ci
tkn pipelinerun logs --last -n ci
kubectl get configmap page -n shop -o jsonpath='{.data.index\.html}'
```

The run fails, with `The page has no title`. The page stays the same, because `deploy` did not run.

## Good to know

- A run is done only one time. To try again, create another PipelineRun, or use `tkn pipeline start release --last`.
- Tasks of `finally` run at the end, also after an error. They are good for a message to the team.
- A Task gives a small text to the next one with `results`, and files with a workspace.
- Each Task is a Pod, and each step is a container in it. `kubectl get pods -n ci` shows them.
- Tekton Triggers starts a PipelineRun when Git sends a webhook.

## Read more

- [Tekton: Pipelines](https://tekton.dev/docs/pipelines/pipelines/)
- [Tekton: PipelineRuns](https://tekton.dev/docs/pipelines/pipelineruns/)
