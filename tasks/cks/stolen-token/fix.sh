#!/bin/bash
set -euo pipefail
cd /opt/incident
user=$(jq -r 'select(.objectRef.name == "cards" and .responseStatus.code == 200) | .user.username' audit.log)
echo "${user##*:}" > account.txt
jq -r --arg u "$user" 'select(.user.username == $u and .verb == "create") | "\(.objectRef.resource) \(.objectRef.name) \(.objectRef.namespace // "")"' audit.log |
  while read -r kind name ns; do kubectl delete "$kind" "$name" ${ns:+-n "$ns"} --wait=true < /dev/null; done
