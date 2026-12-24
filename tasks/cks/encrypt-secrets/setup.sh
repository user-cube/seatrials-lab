#!/bin/bash
# The file has "identity" first, so the API server would write without encryption. The folder is already a volume
# of the API server.
set -euo pipefail
kubectl create namespace vault
kubectl create namespace office
kubectl create secret generic db -n vault --from-literal=word=orange
kubectl create secret generic mail -n office --from-literal=word=lemon
mkdir -p /etc/kubernetes/enc
chmod 700 /etc/kubernetes/enc
cat > /etc/kubernetes/enc/config.yaml <<EOF
apiVersion: apiserver.config.k8s.io/v1
kind: EncryptionConfiguration
resources:
  - resources:
      - secrets
    providers:
      - identity: {}
      - aescbc:
          keys:
            - name: key1
              secret: $(head -c 32 /dev/urandom | base64)
EOF
chmod 600 /etc/kubernetes/enc/config.yaml
file=/etc/kubernetes/manifests/kube-apiserver.yaml
new=$(sed -e 's#^    volumeMounts:$#&\n    - mountPath: /etc/kubernetes/enc\n      name: enc\n      readOnly: true#' \
  -e 's#^  volumes:$#&\n  - hostPath:\n      path: /etc/kubernetes/enc\n      type: Directory\n    name: enc#' $file)
[ "$(grep -c 'name: enc$' <<< "$new")" = 2 ]
before=$(crictl ps -q --name kube-apiserver)
echo "$new" > $file
for _ in $(seq 60); do
  now=$(crictl ps -q --name kube-apiserver)
  if [ -n "$now" ] && [ "$now" != "$before" ] && [ "$(kubectl get --raw /readyz 2> /dev/null)" = ok ]; then exit 0; fi
  sleep 2
done
echo "the API server did not start again" >&2
exit 1
