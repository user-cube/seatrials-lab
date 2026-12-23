#!/bin/bash
# The website on the disk of lab-w1.
set -euo pipefail
mkdir -p /srv/site
echo '<h1>Kept on a persistent volume</h1>' > /srv/site/index.html
