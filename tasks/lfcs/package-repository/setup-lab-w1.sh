#!/bin/bash
set -euo pipefail
export DEBIAN_FRONTEND=noninteractive
apt-get update -q
apt-get install -yq apt-utils gnupg

mkdir -p /srv/repo /root/build
for version in 1.0 1.1 2.0; do
  dir=/root/build/$version; mkdir -p $dir/DEBIAN $dir/usr/bin
  printf 'Package: shop-agent\nVersion: %s\nArchitecture: all\nMaintainer: Shop <shop@example.com>\nDescription: Agent of the shop\n' $version > $dir/DEBIAN/control
  printf '#!/bin/bash\necho "shop-agent %s"\n' $version > $dir/usr/bin/shop-agent
  chmod +x $dir/usr/bin/shop-agent
  dpkg-deb --build --root-owner-group $dir /srv/repo/shop-agent_${version}_all.deb
done
gpg --batch --passphrase '' --quick-generate-key 'Shop packages <shop@example.com>' default default never
cd /srv/repo
apt-ftparchive packages . > Packages
apt-ftparchive release . > Release
gpg --batch --yes --clearsign -o InRelease Release
gpg --armor --export shop@example.com > shop.asc
cat > /etc/systemd/system/shop-repo.service <<'EOF'
[Service]
ExecStart=/usr/bin/python3 -m http.server 8000 --directory /srv/repo
[Install]
WantedBy=multi-user.target
EOF
systemctl daemon-reload
systemctl enable --now shop-repo
