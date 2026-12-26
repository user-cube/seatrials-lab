# Give a certificate to a web server

The private key stays on the server. The CA gets only a request (CSR), and gives back the certificate.

Run every command on `lab-cp`, as root: `sudo -i`.

## 1. Create the key and the request

```bash
mkdir -p /etc/nginx/tls
cd /etc/nginx/tls
umask 077
openssl req -new -newkey rsa:3072 -nodes -subj '/O=Shop/CN=shop.internal' -keyout shop-private -out shop.csr
```

`umask 077` closes the new files to everybody else. `-nodes` leaves the key without a password, so nginx can start alone.

## 2. Sign it with the CA

```bash
cat > shop.ext <<'EOF'
subjectAltName = DNS:shop.internal, DNS:www.shop.internal
extendedKeyUsage = serverAuth
basicConstraints = CA:FALSE
EOF
openssl x509 -req -in shop.csr -CA /opt/ca/ca.crt -CAkey /opt/ca/ca-private -CAcreateserial -days 90 -extfile shop.ext -out shop.crt
chmod 644 shop.crt
```

The browsers and `curl` look only at `subjectAltName`, and not at the `CN`.

## 3. Use it in nginx

```bash
cat > /etc/nginx/sites-available/shop <<'EOF'
server {
    listen 80 default_server;
    listen 443 ssl default_server;
    server_name shop.internal www.shop.internal;
    ssl_certificate     /etc/nginx/tls/shop.crt;
    ssl_certificate_key /etc/nginx/tls/shop-private;
    root /srv/shop;
}
EOF
nginx -t
systemctl reload nginx
```

## 4. Trust the CA

```bash
install -m 644 /opt/ca/ca.crt /usr/local/share/ca-certificates/shop-ca.crt
update-ca-certificates
```

The name must end in `.crt`. On Fedora and Red Hat, the folder is `/etc/pki/ca-trust/source/anchors`, and the command is `update-ca-trust`.

## 5. Find the certificate that ends first

```bash
for file in /opt/certs/*.crt; do
  echo "$(date -d "$(openssl x509 -in "$file" -noout -enddate | cut -d= -f2)" +%s) $(basename "$file")"
done | sort -n | head -1 | cut -d' ' -f2 | tee /opt/ends-first.txt
```

## 6. Confirm

```bash
sleep 1
curl https://shop.internal
openssl s_client -connect shop.internal:443 < /dev/null 2> /dev/null | openssl x509 -noout -issuer -dates -ext subjectAltName
```

## Good to know

- `openssl x509 -in <file> -noout -text` shows everything in a certificate, and `openssl req -in <file> -noout -text` in a request.
- `-checkend 2592000` ends with an error when the certificate has less than 30 days.
- A key and a certificate are a pair when `openssl pkey -in <key> -pubout` and `openssl x509 -in <certificate> -noout -pubkey` give the same.

## Read more

- `man openssl-req`, `man openssl-x509`, `man update-ca-certificates`
- [openssl-x509(1)](https://manpages.ubuntu.com/manpages/noble/man1/openssl-x509.1ssl.html)
