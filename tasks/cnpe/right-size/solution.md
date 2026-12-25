# Find the application that wastes the most memory

A request reserves the memory on a node, and nobody else can use it. So the request is what you pay for, and not the use.

Run every command on `lab-cp`.

## 1. Compare the requests with the use

```bash
until curl -s 'http://lab-cp:30093/allocation?window=1h&aggregate=controller' | jq -e '[.data[0][]? | select(.properties.namespace == "shop" and .ramByteUsageAverage > 0)] | length == 3' > /dev/null; do sleep 10; done
curl -s 'http://lab-cp:30093/allocation?window=1h&aggregate=controller' | jq -r '
  .data[0][] | select(.properties.namespace == "shop") |
  [.properties.controller, .ramByteRequestAverage / 1048576, .ramByteUsageAverage / 1048576, .ramCost] | @tsv'
```

- The first command waits until OpenCost has numbers for the three Deployments
- The columns are the name, the request and the use in Mi, and the cost. One Deployment requests 700 Mi, and uses less than 50 Mi

## 2. Write its name

```bash
name=$(curl -s 'http://lab-cp:30093/allocation?window=1h&aggregate=controller' | jq -r '
  [.data[0][] | select(.properties.namespace == "shop")] |
  max_by(.ramByteRequestAverage - .ramByteUsageAverage).properties.controller')
echo "$name" | tee /opt/most-idle.txt
```

## 3. Lower the request

```bash
kubectl set resources deployment "$name" -n shop --requests=memory=64Mi
kubectl rollout status deployment "$name" -n shop
```

It uses about 40 Mi, so 64 Mi leaves some space. `kubectl set resources` changes only the memory, and the request of CPU and the limit stay.

## 4. Confirm

```bash
kubectl get deployments -n shop -o custom-columns='NAME:.metadata.name,MEMORY:.spec.template.spec.containers[0].resources.requests.memory,LIMIT:.spec.template.spec.containers[0].resources.limits.memory'
```

## Good to know

- With `aggregate=namespace` or `aggregate=label:team`, the same address gives the cost of each team.
- Look at the use of some days, and not of some minutes: an application can need more memory at the end of the month.
- Too little is worse than too much. With a use over the request, the Pod is one of the first to leave a node that has no memory.
- A VerticalPodAutoscaler with `updateMode: "Off"` recommends the values, and changes nothing.

## Read more

- [OpenCost: API](https://opencost.io/docs/integrations/api/)
- [Kubernetes: Resource Management for Pods and Containers](https://kubernetes.io/docs/concepts/configuration/manage-resources-containers/)
