# HAProxy in front of the API servers. It sends the traffic only to those that answer.
set -eo pipefail
export DEBIAN_FRONTEND=noninteractive
apt-get update -q >&2
apt-get install -yq haproxy >&2
{
  cat <<'EOF'
defaults
  mode tcp
  timeout connect 5s
  timeout client 1h
  timeout server 1h
frontend api
  bind :6443
  default_backend masters
backend masters
  balance roundrobin
  option httpchk GET /readyz
EOF
  i=0
  for ip in $MASTERS; do
    i=$((i + 1))
    echo "  server open-cp$i $ip:6443 check check-ssl verify none inter 2s"
  done
} > /etc/haproxy/haproxy.cfg
systemctl restart haproxy
