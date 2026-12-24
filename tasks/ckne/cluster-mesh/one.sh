#!/bin/bash
# lab-cp stays alone in its cluster, and the Pods can run on it.
set -euo pipefail
kubectl delete node lab-w1
kubectl taint node lab-cp node-role.kubernetes.io/control-plane-
