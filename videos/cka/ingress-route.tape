# The solution of the task ingress-route.
# task: ingress-route

# en: 1. Look at the class, the Services and the certificate
# pt: 1. Vê a classe, os Services e o certificado
Sleep 500ms
Type "seatrials ssh lab-cp"
Enter
Wait+Screen /user@lab-cp/
Sleep 600ms
Type "k get ingressclass"
Enter
Wait /\$$/
Sleep 2.5s
Type "k get service,secret -n shop"
Enter
Wait /\$$/
Sleep 4s

# en: 2. One command creates the Ingress. The * makes the path a Prefix.
# pt: 2. Um comando cria o Ingress. O * faz do caminho um Prefix.
Type "k create ingress shop -n shop --class=traefik --rule='shop.example.com/admin*=admin:8080,tls=shop-tls' --rule='shop.example.com/*=store:80,tls=shop-tls'"
Enter
Wait+Screen /created/
Sleep 3s
Type "k describe ingress shop -n shop | grep -A8 TLS"
Enter
Wait /\$$/
Sleep 4s
Ctrl+L
Sleep 300ms
Hide
Type@1ms 'until curl -s -H "Host: shop.example.com" localhost:30080/admin | grep -q admin && curl -kv --resolve shop.example.com:30443:127.0.0.1 https://shop.example.com:30443/ 2>&1 | grep -q "CN=shop.example.com"; do sleep 1; done; clear'
Enter
Sleep 1s
Wait@600s /\$$/
Sleep 300ms
Show
Sleep 300ms

# en: 3. Confirm: each path goes to its Service
# pt: 3. Confirma: cada caminho vai para o seu Service
Type "curl -H 'Host: shop.example.com' http://localhost:30080/"
Enter
Wait /\$$/
Sleep 2.5s
Type "curl -H 'Host: shop.example.com' http://localhost:30080/admin"
Enter
Wait /\$$/
Sleep 3s

# en: HTTPS uses the certificate of the Secret
# pt: O HTTPS usa o certificado do Secret
Type "curl -kv --resolve shop.example.com:30443:127.0.0.1 https://shop.example.com:30443/ 2>&1 | grep -E 'subject:|store'"
Enter
Wait /\$$/
Sleep 4s
Sleep 2s
