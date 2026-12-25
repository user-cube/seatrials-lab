# Creates the first control plane node. The last two lines are the command that
# joins a node, and the key that a control plane node also needs.
set -eo pipefail
key=$(kubeadm certs certificate-key)
# Without the version, kubeadm asks the internet for the newest one.
args=(--kubernetes-version="$(kubeadm version -o short)" --apiserver-advertise-address="$NODE_IP" --pod-network-cidr=10.244.0.0/16)
# Cilium uses the address of the load balancer, so the certificate has it too.
if [ -n "$ENDPOINT" ]; then args+=(--control-plane-endpoint="$ENDPOINT" --apiserver-cert-extra-sans="$API" --upload-certs --certificate-key="$key"); fi
kubeadm init "${args[@]}" >&2
if [ "$NETWORK" = calico ]; then
  kubectl apply -f /etc/kubernetes/calico.yaml >&2
  # The nodes have two addresses. Calico uses the one that Kubernetes knows.
  kubectl set env daemonset/calico-node -n kube-system IP_AUTODETECTION_METHOD=kubernetes-internal-ip >&2
fi
kubeadm token create --print-join-command
echo "$key"
