#!/bin/bash
set -euo pipefail
cat > /etc/sssd/sssd.conf <<'EOF'
[sssd]
services = nss, pam
domains = shop

[domain/shop]
id_provider = ldap
auth_provider = ldap
ldap_uri = ldap://lab-w1
ldap_search_base = dc=shop,dc=internal
ldap_id_use_start_tls = true
ldap_tls_cacert = /etc/ssl/certs/shop-ldap.crt
cache_credentials = true
EOF
chmod 600 /etc/sssd/sssd.conf
sssctl config-check
pam-auth-update --enable mkhomedir
systemctl enable sssd
systemctl restart sssd
timeout 20 bash -c 'until id maria; do sleep 1; done'
getent group sailors
