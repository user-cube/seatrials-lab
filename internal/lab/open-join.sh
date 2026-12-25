# Joins one node, as a control plane node when there is a key.
set -eo pipefail
read -ra command <<< "$JOIN"
if [ -n "$KEY" ]; then command+=(--control-plane --certificate-key="$KEY" --apiserver-advertise-address="$NODE_IP"); fi
"${command[@]}" >&2
