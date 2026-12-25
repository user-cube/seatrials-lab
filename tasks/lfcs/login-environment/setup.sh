#!/bin/bash
set -euo pipefail
export DEBIAN_FRONTEND=noninteractive
apt-get update -q
apt-get install -yq libpam-modules

useradd -m -s /bin/bash ana
useradd -m -s /bin/bash rui
groupadd students
usermod -aG students rui
mkdir -p /opt/shop/bin
printf '#!/bin/bash\necho "shop in $SHOP_REGION"\n' > /opt/shop/bin/shop-info
chmod +x /opt/shop/bin/shop-info
