#!/bin/bash
# The second control plane node, with the command that init.sh printed.
set -euo pipefail
$PREVIOUS --apiserver-advertise-address=10.110.0.12
