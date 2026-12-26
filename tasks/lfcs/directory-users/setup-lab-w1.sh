#!/bin/bash
set -euo pipefail
export DEBIAN_FRONTEND=noninteractive
apt-get update -q
apt-get install -yq slapd ldap-utils openssl

printf 'slapd slapd/internal/adminpw password anchor\nslapd slapd/internal/generated_adminpw password anchor\nslapd slapd/password1 password anchor\nslapd slapd/password2 password anchor\nslapd slapd/domain string shop.internal\nslapd shared/organization string Shop\nslapd slapd/purge_database boolean true\nslapd slapd/move_old_database boolean true\n' | debconf-set-selections
dpkg-reconfigure -f noninteractive slapd
mkdir -p /etc/ldap/tls /srv/ca
openssl req -x509 -newkey rsa:2048 -nodes -days 3650 -subj '/CN=lab-w1' -addext 'subjectAltName=DNS:lab-w1' -keyout /etc/ldap/tls/private -out /etc/ldap/tls/server.crt 2>/dev/null
chown -R openldap: /etc/ldap/tls
cp /etc/ldap/tls/server.crt /srv/ca/shop-ldap.crt
ldapmodify -Q -Y EXTERNAL -H ldapi:/// <<'EOF'
dn: cn=config
changetype: modify
add: olcTLSCertificateFile
olcTLSCertificateFile: /etc/ldap/tls/server.crt
-
add: olcTLSCertificateKeyFile
olcTLSCertificateKeyFile: /etc/ldap/tls/private
EOF
ldapadd -x -D cn=admin,dc=shop,dc=internal -w anchor <<EOF
dn: ou=people,dc=shop,dc=internal
objectClass: organizationalUnit
ou: people

dn: ou=groups,dc=shop,dc=internal
objectClass: organizationalUnit
ou: groups

dn: cn=sailors,ou=groups,dc=shop,dc=internal
objectClass: posixGroup
cn: sailors
gidNumber: 7000
memberUid: maria
memberUid: jorge

dn: uid=maria,ou=people,dc=shop,dc=internal
objectClass: inetOrgPerson
objectClass: posixAccount
uid: maria
sn: Silva
cn: Maria Silva
uidNumber: 7001
gidNumber: 7000
homeDirectory: /home/maria
loginShell: /bin/bash
userPassword: $(slappasswd -s compass-7)

dn: uid=jorge,ou=people,dc=shop,dc=internal
objectClass: inetOrgPerson
objectClass: posixAccount
uid: jorge
sn: Costa
cn: Jorge Costa
uidNumber: 7002
gidNumber: 7000
homeDirectory: /home/jorge
loginShell: /bin/bash
userPassword: $(slappasswd -s sextant-3)
EOF
printf '[Service]\nExecStart=/usr/bin/python3 -m http.server 8000 --directory /srv/ca\n' > /etc/systemd/system/lab-ca.service
systemctl daemon-reload
systemctl start lab-ca
