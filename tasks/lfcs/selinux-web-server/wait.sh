#!/bin/bash
# Runs on the other node: waits until lab-cp goes down, and comes back.
set -uo pipefail
ssh_answers() { timeout 3 bash -c 'exec 3<> /dev/tcp/10.110.0.11/22 && head -c 4 <&3 | grep -q SSH' 2> /dev/null; }
for _ in $(seq 60); do
  if ! ssh_answers; then down=yes; break; fi
  sleep 0.5
done
if [ -z "${down:-}" ]; then echo "lab-cp did not restart" >&2; exit 1; fi
ok=0
for _ in $(seq 90); do
  if ssh_answers; then ok=$((ok + 1)); else ok=0; fi
  if [ $ok = 5 ]; then exit 0; fi
  sleep 1
done
echo "lab-cp did not come back" >&2
exit 1
