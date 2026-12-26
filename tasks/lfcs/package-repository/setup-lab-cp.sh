#!/bin/bash
set -euo pipefail
export DEBIAN_FRONTEND=noninteractive
apt-get update -q
apt-get install -yq tree man-db

printf '#!/bin/bash\necho broken; exit 1\n' > /usr/bin/tree
