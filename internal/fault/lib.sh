# Functions for the scripts of the faults. Each script starts with this file.
# The application of the faults lives in its own namespace, tidepool.

# app creates the application: a web server with a Service, and a client.
app() {
  kubectl wait --for=delete namespace/tidepool --timeout=120s > /dev/null 2>&1 || true
  kubectl create namespace tidepool
  app_pods
}
app_pods() {
  kubectl create deployment web -n tidepool --image=nginx:alpine --replicas=2
  kubectl expose deployment web -n tidepool --port=80
  kubectl create deployment client -n tidepool --image=nginx:alpine
}
app_ready() {
  kubectl rollout status deployment/web -n tidepool --timeout=180s
  kubectl rollout status deployment/client -n tidepool --timeout=180s
}

# The checks print what they find, and look only at the result.
api_answers() {
  if kubectl get --raw /readyz --request-timeout=5s > /dev/null 2>&1; then return 0; fi
  echo "the API server does not answer"
  return 1
}
nodes_ready() {
  api_answers || return 1
  bad=$(kubectl get nodes --no-headers | awk '$2 !~ /^Ready/ { print $1 " is " $2 }' | paste -sd, -)
  if [ -z "$bad" ]; then return 0; fi
  echo "$bad"
  return 1
}
pods_ready() {
  api_answers || return 1
  for name in web client; do
    read -r want ready <<< "$(kubectl get deployment "$name" -n tidepool -o jsonpath='{.spec.replicas} {.status.readyReplicas}' 2> /dev/null)"
    if [ "${want:-0}" -lt 1 ] || [ "${ready:-0}" != "$want" ]; then
      echo "the Deployment $name has ${ready:-0} ready Pods of ${want:-0}"
      return 1
    fi
  done
}
web_answers() {
  pods_ready || return 1
  if timeout 15 kubectl exec -n tidepool deployment/client -- wget -qO- -T 3 http://web 2> /dev/null | grep -q 'Welcome to nginx'; then return 0; fi
  echo "http://web does not answer to the client"
  return 1
}

# down waits until a container of the control plane does not run.
down() {
  for _ in $(seq 90); do
    if ! crictl ps -q --name "^$1\$" | grep -q .; then return 0; fi
    sleep 1
  done
  echo "$1 still runs" >&2
  return 1
}
# edit replaces text in a file, and fails if the text is not there. The kubelet
# reads the folder of the manifests, so the file changes in one step.
edit() {
  new=$(sed "$2" "$1")
  if [ "$new" = "$(cat "$1")" ]; then echo "$1 did not change" >&2; return 1; fi
  echo "$new" > "$1"
}
