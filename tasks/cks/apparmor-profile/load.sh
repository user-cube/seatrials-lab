#!/bin/bash
set -euo pipefail
apparmor_parser -r /etc/apparmor.d/deny-writes
