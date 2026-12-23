# Run a job on a schedule

A CronJob makes a Job each time its schedule says so, and the Job makes the Pod. So there are three levels in the file, and each setting belongs to one of them.

Run every command on `lab-cp`.

## 1. Let kubectl write the file

```bash
kubectl create cronjob cleanup -n jobs --image=busybox:1.37 --schedule='*/15 * * * *' --dry-run=client -o yaml -- echo cleaned > cleanup.yaml
```

The five fields of the schedule are the minute, the hour, the day of the month, the month and the day of the week. `*/15` in the first means every 15 minutes.

## 2. Add the limits

```bash
vi cleanup.yaml
```

Add `concurrencyPolicy` to the CronJob, and `activeDeadlineSeconds` and `backoffLimit` to the Job:

```yaml
apiVersion: batch/v1
kind: CronJob
metadata:
  name: cleanup
  namespace: jobs
spec:
  schedule: "*/15 * * * *"
  concurrencyPolicy: Forbid
  jobTemplate:
    spec:
      activeDeadlineSeconds: 60
      backoffLimit: 2
      template:
        spec:
          restartPolicy: Never
          containers:
            - name: cleanup
              image: busybox:1.37
              command: ["echo", "cleaned"]
```

```bash
kubectl apply -f cleanup.yaml
```

## 3. Run it now

```bash
kubectl create job cleanup-now -n jobs --from=cronjob/cleanup
kubectl wait job/cleanup-now -n jobs --for=condition=Complete --timeout=60s
```

If you change the CronJob later, this Job does not change. Delete it and make it again.

## 4. Confirm

```bash
kubectl get cronjob,job -n jobs
kubectl logs -n jobs job/cleanup-now
```

The log says `cleaned`.

## Good to know

- `kubectl explain cronjob.spec.jobTemplate.spec` lists the fields of the Job, with what each one does.
- `concurrencyPolicy: Replace` stops the old Job and starts the new one. The default, `Allow`, runs both.
- `activeDeadlineSeconds` also exists in the Pod. There, it only stops that Pod, and the Job tries again.
- `completions` and `parallelism` are for a Job with more than one Pod: how many have to finish, and how many run at the same time.
- `restartPolicy` of a Job is `Never` or `OnFailure`. `Always` is not allowed.

## Read more

- [CronJob](https://kubernetes.io/docs/concepts/workloads/controllers/cron-jobs/)
- [Jobs](https://kubernetes.io/docs/concepts/workloads/controllers/job/)
