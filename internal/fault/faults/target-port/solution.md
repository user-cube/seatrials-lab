# The Service used a port where nobody listens

The Service `web` had `targetPort: 8080`, and nginx listens on the port 80.

1. A Pod answers on its port 80, and the endpoints have another port:

```bash
kubectl get endpointslices -n tidepool
kubectl exec -n tidepool deployment/client -- wget -qO- -T 3 http://web
kubectl exec -n tidepool deployment/client -- wget -qO- -T 3 http://<the IP of a web Pod>
```

2. Correct the port of the Service:

```bash
kubectl patch service web -n tidepool -p '{"spec":{"ports":[{"port":80,"targetPort":80}]}}'
```

Read more: [Debug Services](https://kubernetes.io/docs/tasks/debug/debug-application/debug-service/)
