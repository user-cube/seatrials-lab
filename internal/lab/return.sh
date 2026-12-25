# Waits until the containers have started again after a stop. The task can have
# broken some of them, or the API server, so this is not an error: it ends when
# the number of ready containers stays the same, or after about a minute. An
# open lab sets PATIENCE and LIMIT, because there nobody runs against a clock.
if [ ! -f /etc/kubernetes/admin.conf ]; then exit 0; fi
boot=$(date -u -d "$(uptime -s)" +%FT%TZ)
last='' same=0
while [ "$SECONDS" -lt "${LIMIT:-60}" ]; do
  count=$(timeout 3 kubectl get pods -A -o jsonpath='{range .items[*]}{range .spec.containers[*]}{"c\n"}{end}{range .status.containerStatuses[*]}{.ready} {.state.running.startedAt}{"\n"}{end}{end}' 2> /dev/null |
    awk -v boot="$boot" '$1 == "c" { total++ } $1 == "true" && $2 >= boot { ready++ } END { print ready + 0, total + 0 }')
  read -r ready total <<< "$count"
  if [ "$total" -gt 0 ] && [ "$ready" = "$total" ]; then exit 0; fi
  if [ "$ready" -gt 0 ] && [ "$count" = "$last" ]; then same=$((same + 1)); else same=0; fi
  if [ "$same" -ge "${PATIENCE:-8}" ]; then exit 0; fi
  last=$count
  sleep 2
done
exit 0
