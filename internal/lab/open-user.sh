# kubectl for the normal user of a control plane node.
home=$(getent passwd "$SUDO_USER" | cut -d: -f6)
install -d -o "$SUDO_USER" "$home/.kube"
install -m 600 -o "$SUDO_USER" /etc/kubernetes/admin.conf "$home/.kube/config"
