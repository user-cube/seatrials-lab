# A kubelet that starts while the API server is down does not use a change to a
# static Pod before it starts again. In a lab that never stopped, the change
# works at once. So this restarts the kubelet after each change, in the
# background, until the API server answers.
[ -d /etc/kubernetes/manifests ] && [ -f /etc/kubernetes/admin.conf ] || exit 0
systemctl stop seatrials-kubelet 2> /dev/null || true
systemd-run --quiet --collect --unit=seatrials-kubelet bash -c '
  files() { cat /etc/kubernetes/manifests/*.yaml 2> /dev/null | cksum; }
  before=$(files)
  until [ "$(kubectl --kubeconfig /etc/kubernetes/admin.conf --request-timeout=3s get --raw /readyz 2> /dev/null)" = ok ]; do
    sleep 3
    if [ "$(files)" != "$before" ]; then
      sleep 2
      before=$(files)
      systemctl restart kubelet
    fi
  done'
