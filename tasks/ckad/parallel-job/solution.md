# Share the work of a Job between Pods

A Job can use more than one Pod. `completions` says how many have to finish, and `parallelism` how many run at the same time. With `completionMode: Indexed`, each Pod also gets a number, so it knows which part of the work is its own.

Run every command on `lab-cp`.

## 1. Let kubectl write the file

```bash
kubectl create job render -n studio --image=busybox:1.37 --dry-run=client -o yaml -- sh -c 'echo frame $JOB_COMPLETION_INDEX; sleep 5' > render.yaml
```

Kubernetes puts the number in the variable `JOB_COMPLETION_INDEX`. The single quotes keep the shell of `lab-cp` from replacing it.

## 2. Add the numbers

```bash
vi render.yaml
```

Add `completions`, `parallelism` and `completionMode` to the `spec` of the Job, not to the one of the Pod:

```yaml
apiVersion: batch/v1
kind: Job
metadata:
  name: render
  namespace: studio
spec:
  completions: 6
  parallelism: 3
  completionMode: Indexed
  template:
    spec:
      restartPolicy: Never
      containers:
        - name: render
          image: busybox:1.37
          command: ["sh", "-c", "echo frame $JOB_COMPLETION_INDEX; sleep 5"]
```

```bash
kubectl apply -f render.yaml
```

## 3. Watch it

```bash
kubectl get pods -n studio
kubectl wait job/render -n studio --for=condition=Complete --timeout=120s
```

At most 3 Pods run together. When one finishes, the next one starts.

## 4. Confirm

```bash
kubectl get job render -n studio
kubectl logs -n studio -l job-name=render --max-log-requests=6 | sort
```

The Job shows `6/6`, and the logs go from `frame 0` to `frame 5`.

## If you made a mistake

Most fields of a Job can not change after you create it. Delete it, and create it again:

```bash
kubectl delete job render -n studio
kubectl apply -f render.yaml
```

## Good to know

- Without `completionMode: Indexed`, all the Pods are the same, and none of them knows its number.
- `kubectl logs -l` shows 5 Pods at most. `--max-log-requests` changes that.
- The names of the Pods also have the number: `render-0-...`, `render-1-...`.
- `backoffLimit` says how many failures the whole Job accepts, and `backoffLimitPerIndex` how many each number accepts.
- `ttlSecondsAfterFinished` deletes a Job some time after it finishes.

## Read more

- [Jobs](https://kubernetes.io/docs/concepts/workloads/controllers/job/)
- [Indexed Job for Parallel Processing with Static Work Assignment](https://kubernetes.io/docs/tasks/job/indexed-parallel-processing-static/)
