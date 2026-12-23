#!/bin/bash
# The metrics-server, and three Pods with two containers. The Pod that uses the most memory is not the one
# with the largest container. The names change place each time.
set -euo pipefail
version=v0.9.2
curl -fsSL "https://github.com/kubernetes-sigs/metrics-server/releases/download/$version/components.yaml" |
  sed 's/^\( *\)- --kubelet-preferred-address-types=.*/\1- --kubelet-preferred-address-types=InternalIP\n\1- --kubelet-insecure-tls/' |
  kubectl apply -f -

kubectl create namespace media
first=$((RANDOM % 3))
big=$((RANDOM % 2))
for i in 0 1 2; do
  # In MiB: two medium containers, one large next to a small one, and two small ones.
  case $(((i + first) % 3)) in
    0) use=(34 34) ;;
    1) use=(48 2); [ $big = 0 ] || use=(2 48) ;;
    2) use=(8 4) ;;
  esac
  kubectl apply -f - <<EOF
apiVersion: v1
kind: Pod
metadata:
  name: encoder-$((i + 1))
  namespace: media
  labels:
    app: encoder
spec:
  terminationGracePeriodSeconds: 1
  containers:
    - name: worker
      image: busybox:1.37
      command: ["sh", "-c", "dd if=/dev/zero of=/work/data bs=1M count=${use[0]} 2>/dev/null; while :; do sleep 5; done"]
      volumeMounts:
        - name: worker
          mountPath: /work
    - name: cache
      image: busybox:1.37
      command: ["sh", "-c", "dd if=/dev/zero of=/work/data bs=1M count=${use[1]} 2>/dev/null; while :; do sleep 5; done"]
      volumeMounts:
        - name: cache
          mountPath: /work
  volumes:
    - name: worker
      emptyDir:
        medium: Memory
    - name: cache
      emptyDir:
        medium: Memory
EOF
done
kubectl wait pods -n media -l app=encoder --for=condition=Ready --timeout=180s
kubectl rollout status deployment/metrics-server -n kube-system --timeout=180s
# The numbers of all the containers come after one or two rounds of 15 seconds.
for _ in $(seq 40); do
  if [ "$(kubectl top pods -n media --containers --no-headers 2>/dev/null | awk '$4 + 0 > 30' | wc -l)" = 3 ]; then exit 0; fi
  sleep 3
done
echo "kubectl top does not show the containers" >&2
exit 1
