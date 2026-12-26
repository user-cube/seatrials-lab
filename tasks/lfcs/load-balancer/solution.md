# Divide the requests between servers

nginx is a reverse proxy: it receives the request, and asks another server. `upstream` is the list of these servers.

Run every command on `lab-cp`, as root: `sudo -i`.

## 1. Write the site

```bash
cat > /etc/nginx/sites-available/shop <<'EOF'
upstream shop {
    server lab-w1:8081;
    server lab-w1:8082;
    server lab-w1:8083 backup;
}

server {
    listen 80 default_server;

    location / {
        proxy_pass http://shop;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
    }

    location = /status {
        return 200 "ok\n";
    }
}
EOF
ln -s /etc/nginx/sites-available/shop /etc/nginx/sites-enabled/shop
rm /etc/nginx/sites-enabled/default
```

- Without another word, nginx gives one request to each server, in turn
- `backup` is for the server that waits until the others fail
- The default site also has `default_server` for the port 80, and only one can have it

## 2. Check and load

```bash
nginx -t
systemctl reload nginx
systemctl enable nginx
```

## 3. Confirm

```bash
sleep 2
for _ in $(seq 6); do curl -s http://localhost/; done
curl http://localhost/status
```

## Good to know

- `weight=3` after a server gives it three times more requests. `least_conn;` in the upstream chooses the server with fewer connections, and `ip_hash;` keeps each client in the same one.
- `502 Bad Gateway`: no server answered. The reason is in `/var/log/nginx/error.log`.
- `proxy_pass http://shop/;`, with the last `/`, takes the path of the `location` out of the request.
- HAProxy does the same with `frontend`, `backend`, and `balance roundrobin`.

## Read more

- `man nginx`, and the examples in `/usr/share/doc/nginx`
- [nginx: HTTP Load Balancing](https://nginx.org/en/docs/http/load_balancing.html)
