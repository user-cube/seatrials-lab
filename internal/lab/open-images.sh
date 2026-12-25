# Downloads the images of a cluster, so that each node has them from the start.
set -eo pipefail
kubeadm config images pull --kubernetes-version "$(kubeadm version -o short)" >&2
curl -fsSL "https://raw.githubusercontent.com/projectcalico/calico/$CALICO_VERSION/manifests/calico.yaml" -o /etc/kubernetes/calico.yaml
awk '$1 == "image:" { print $2 }' /etc/kubernetes/calico.yaml | tr -d "\"'" | sort -u | while read -r image; do crictl pull "$image" >&2; done
touch /etc/kubernetes/ready
