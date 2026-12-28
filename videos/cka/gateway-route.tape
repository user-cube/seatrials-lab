# The solution of the task gateway-route.
# task: gateway-route

# en: 1. Look at the class and the Services
# pt: 1. Vê a classe e os Services
Sleep 500ms
Type "seatrials ssh lab-cp"
Enter
Wait+Screen /user@lab-cp/
Sleep 600ms
Type "k get gatewayclass"
Enter
Wait /\$$/
Sleep 2.5s
Type "k get service -n shop"
Enter
Wait /\$$/
Sleep 3.5s
Ctrl+L
Sleep 300ms

# en: 2. The Gateway is the entry: a class, a port and a protocol
# pt: 2. O Gateway é a entrada: uma classe, uma porta e um protocolo
Type "vim gateway.yaml"
Enter
Wait+Screen /New/
Sleep 600ms
Type@60ms ":set paste"
Enter
Sleep 300ms
Type "i"
Type@8ms "apiVersion: gateway.networking.k8s.io/v1"
Enter
Type@8ms "kind: Gateway"
Enter
Type@8ms "metadata:"
Enter
Type@8ms "  name: web"
Enter
Type@8ms "  namespace: shop"
Enter
Type@8ms "spec:"
Enter
Type@8ms "  gatewayClassName: traefik"
Enter
Type@8ms "  listeners:"
Enter
Type@8ms "    - name: http"
Enter
Type@8ms "      protocol: HTTP"
Enter
Type@8ms "      port: 80"
Sleep 2.5s
Escape
Sleep 500ms
Type@110ms ":wq"
Enter
Wait /\$$/
Sleep 700ms

# en: 3. The HTTPRoute sends the paths to the Services
# pt: 3. A HTTPRoute envia os caminhos para os Services
Type "vim route.yaml"
Enter
Wait+Screen /New/
Sleep 600ms
Type@60ms ":set paste"
Enter
Sleep 300ms
Type "i"
Type@8ms "apiVersion: gateway.networking.k8s.io/v1"
Enter
Type@8ms "kind: HTTPRoute"
Enter
Type@8ms "metadata:"
Enter
Type@8ms "  name: shop"
Enter
Type@8ms "  namespace: shop"
Enter
Type@8ms "spec:"
Enter
Type@8ms "  parentRefs:"
Enter
Type@8ms "    - name: web"
Enter
Type@8ms "  hostnames:"
Enter
Type@8ms "    - shop.example.com"
Enter
Type@8ms "  rules:"
Enter
Type@8ms "    - matches:"
Enter
Type@8ms "        - path:"
Enter
Type@8ms "            type: PathPrefix"
Enter
Type@8ms "            value: /api"
Enter
Type@8ms "      backendRefs:"
Enter
Type@8ms "        - name: api"
Enter
Type@8ms "          port: 80"
Enter
Type@8ms "    - backendRefs:"
Enter
Type@8ms "        - name: store"
Enter
Type@8ms "          port: 80"
Sleep 2.5s
Escape
Sleep 500ms
Type@110ms ":wq"
Enter
Wait /\$$/
Sleep 700ms
Type "k apply -f gateway.yaml -f route.yaml"
Enter
Wait+Screen /httproute.*created/
Sleep 2.5s
Hide
Type@1ms "until curl -s -H 'Host: shop.example.com' localhost:30080/api | grep -q api; do sleep 1; done; sleep 3; clear"
Enter
Sleep 1s
Wait@600s /\$$/
Sleep 300ms
Show
Sleep 300ms

# en: 4. Confirm: each path goes to its Service
# pt: 4. Confirma: cada caminho vai para o seu Service
Type "k get gateway,httproute -n shop"
Enter
Wait /\$$/
Sleep 2.5s
Type "curl -H 'Host: shop.example.com' http://localhost:30080/"
Enter
Wait /\$$/
Sleep 2.5s
Type "curl -H 'Host: shop.example.com' http://localhost:30080/api"
Enter
Wait /\$$/
Sleep 4s
Sleep 2s
