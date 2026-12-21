# Waits until every node is Ready and every container has started since this
# VM booted. After a clone, the API server shows the old status for a while.
# Each "@count" line tells the tool how many containers are ready.
boot=$(date -u -d "$(uptime -s)" +%FT%TZ)
for _ in $(seq 120); do
  count=$(kubectl get pods -A -o jsonpath='{range .items[*]}{range .spec.containers[*]}{"c\n"}{end}{range .status.containerStatuses[*]}{.ready} {.state.running.startedAt}{"\n"}{end}{end}' 2> /dev/null |
    awk -v boot="$boot" '$1 == "c" { total++ } $1 == "true" && $2 >= boot { ready++ } END { print ready + 0, total + 0 }')
  echo "@count $count" >&2
  read -r ready total <<< "$count"
  if [ "$total" -gt 0 ] && [ "$ready" = "$total" ] &&
    kubectl wait --for=condition=Ready nodes --all --timeout=1s > /dev/null 2>&1; then
    exit 0
  fi
  sleep 2
done
kubectl get nodes,pods -A >&2
echo "the cluster did not become ready in 4 minutes" >&2
exit 1
