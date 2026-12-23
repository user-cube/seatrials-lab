# Scale an application with its load

A HorizontalPodAutoscaler (HPA) compares the use of the Pods with a target, and changes the replicas of the Deployment.

Run every command on `lab-cp`.

## 1. Look at the application

```bash
kubectl top pods -n front
kubectl get deployment web -n front -o jsonpath='{.spec.template.spec.containers[0].resources}'
```

`kubectl top` works, so there are metrics. The container requests `50m` of CPU, so the HPA can calculate a percentage.

## 2. Create the HPA

Save this as `hpa.yaml`:

```yaml
apiVersion: autoscaling/v2
kind: HorizontalPodAutoscaler
metadata:
  name: web
  namespace: front
spec:
  scaleTargetRef:
    apiVersion: apps/v1
    kind: Deployment
    name: web
  minReplicas: 2
  maxReplicas: 6
  metrics:
    - type: Resource
      resource:
        name: cpu
        target:
          type: Utilization
          averageUtilization: 60
  behavior:
    scaleDown:
      stabilizationWindowSeconds: 60
```

```bash
kubectl apply -f hpa.yaml
```

`kubectl autoscale` can write all of it except `behavior`:

```bash
kubectl autoscale deployment web -n front --min=2 --max=6 --cpu=60% --dry-run=client -o yaml > hpa.yaml
```

## 3. Check the result

```bash
kubectl get hpa -n front
```

At first, `TARGETS` shows `<unknown>`. After about 30 seconds it shows a number, and the Deployment has 2 replicas.

## Good to know

- `averageUtilization` is a percentage of the request, not of the limit. Without a request, `TARGETS` stays `<unknown>`.
- `kubectl describe hpa web -n front` says why an HPA does not scale. `ScalingActive` is about the metrics.
- `kubectl explain hpa.spec.behavior.scaleDown` shows the fields. The default is 300 seconds to remove replicas, and 0 to add them.
- While an HPA manages a Deployment, do not set `replicas` yourself: the HPA changes it again.

## Read more

- [Horizontal Pod Autoscaling](https://kubernetes.io/docs/concepts/workloads/autoscaling/horizontal-pod-autoscale/)
- [HorizontalPodAutoscaler walkthrough](https://kubernetes.io/docs/tasks/run-application/horizontal-pod-autoscale-walkthrough/)
