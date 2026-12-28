# The solution of the task service-exposure.
# task: service-exposure

# en: 1. The Service has no endpoints. Compare its selector with the Pods.
# pt: 1. O Service não tem endpoints. Compara o selector com os Pods.
Sleep 500ms
Type "seatrials ssh lab-cp"
Enter
Wait+Screen /user@lab-cp/
Sleep 600ms
Type "k get endpointslices -n shop"
Enter
Wait /\$$/
Sleep 2.5s
Type "k get service web -n shop -o wide"
Enter
Wait /\$$/
Sleep 2.5s
Type "k get pods -n shop -L app"
Enter
Wait /\$$/
Sleep 1s

# en: It looks for app=website, and the Pods have app=web
# pt: Procura app=website, e os Pods têm app=web
Sleep 4.5s

# en: 2. The container listens on 8080, and the Service sends traffic to 80
# pt: 2. O contentor escuta na 8080, e o Service envia o tráfego para a 80
Type `k get deployment web -n shop -o jsonpath='{.spec.template.spec.containers[0].ports}{"\n"}'`
Enter
Wait /\$$/
Sleep 4s
Ctrl+L
Sleep 300ms

# en: 3. Correct both. targetPort can be the name of the port.
# pt: 3. Corrige os dois. O targetPort pode ser o nome da porta.
Type "k edit service web -n shop"
Enter
Wait+Screen /apiVersion/
Sleep 800ms
Type@60ms ":set paste"
Enter
Sleep 300ms
Type@90ms "/targetPort: 80"
Enter
Sleep 900ms
Type@90ms "WC"
Type@90ms "http"
Escape
Sleep 900ms
Type@90ms "/app: website"
Enter
Sleep 900ms
Type@90ms "WC"
Type@90ms "web"
Escape
Sleep 900ms
Sleep 1.5s
Type@110ms ":wq"
Enter
Wait /\$$/
Sleep 1s
Type "k exec -n shop deploy/client -- wget -qO- -T 2 web | grep title"
Enter
Wait+Screen /Welcome/
Sleep 3s

# en: 4. Let kubectl write the NodePort Service, and add the port 30080
# pt: 4. Deixa o kubectl escrever o Service NodePort, e junta a porta 30080
Type "k expose deployment web -n shop --name=web-public --type=NodePort --port=80 --target-port=http --dry-run=client -o yaml > web-public.yaml"
Enter
Wait /\$$/
Sleep 1.5s
Type "vim web-public.yaml"
Enter
Wait+Screen /apiVersion/
Sleep 800ms
Type@60ms ":set paste"
Enter
Sleep 300ms
Type@90ms "/targetPort"
Enter
Sleep 900ms
Type@90ms "o"
Type@8ms "    nodePort: 30080"
Sleep 1s
Escape
Sleep 900ms
Sleep 1.5s
Type@110ms ":wq"
Enter
Wait /\$$/
Sleep 1s
Type "k apply -f web-public.yaml"
Enter
Wait+Screen /created/
Sleep 1.5s
Ctrl+L
Sleep 300ms

# en: 5. Confirm: it answers on both nodes
# pt: 5. Confirma: responde nos dois nós
Type "curl -s http://10.110.0.11:30080 | grep title"
Enter
Wait+Screen /Welcome/
Sleep 2.5s
Type "curl -s http://10.110.0.12:30080 | grep title"
Enter
Wait /\$$/
Sleep 4s
Sleep 2s
