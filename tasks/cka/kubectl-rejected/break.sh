#!/bin/bash
# Gives the API server a certificate that ended yesterday, with the same names and key.
set -euo pipefail
pki=/etc/kubernetes/pki
dir=$(mktemp -d)
openssl x509 -x509toreq -in $pki/apiserver.crt -signkey $pki/apiserver.key -out "$dir/apiserver.csr" 2> /dev/null
names=$(openssl x509 -in $pki/apiserver.crt -noout -ext subjectAltName | tail -1 | sed 's/IP Address:/IP:/g; s/^ *//')
touch "$dir/index.txt"
cat > "$dir/ca.conf" <<EOF
[ca]
default_ca = lab
[lab]
database = $dir/index.txt
new_certs_dir = $dir
rand_serial = yes
default_md = sha256
policy = any
[any]
commonName = supplied
[server]
basicConstraints = critical,CA:FALSE
keyUsage = critical,digitalSignature,keyEncipherment
extendedKeyUsage = serverAuth
authorityKeyIdentifier = keyid
subjectAltName = $names
EOF
openssl ca -batch -notext -config "$dir/ca.conf" -extensions server -cert $pki/ca.crt -keyfile $pki/ca.key \
  -startdate "$(date -u -d '366 days ago' +%Y%m%d%H%M%SZ)" -enddate "$(date -u -d yesterday +%Y%m%d%H%M%SZ)" \
  -in "$dir/apiserver.csr" -out "$dir/apiserver.crt" 2> /dev/null
if openssl x509 -in "$dir/apiserver.crt" -noout -checkend 0 > /dev/null; then echo "the certificate did not end" >&2; exit 1; fi
cat "$dir/apiserver.crt" > $pki/apiserver.crt
rm -r "$dir"
crictl stop "$(crictl ps -q --name kube-apiserver)" > /dev/null
for _ in $(seq 90); do
  if [[ $(kubectl get nodes 2>&1) == *'certificate has expired'* ]]; then exit 0; fi
  sleep 1
done
echo "kubectl still accepts the certificate" >&2
exit 1
