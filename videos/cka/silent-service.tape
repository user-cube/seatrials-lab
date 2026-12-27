# The solution of the task silent-service.
# task: silent-service

# en: 1. The Service orders does not answer, but it has the address of its Pod
# pt: 1. O Service orders não responde, mas tem o endereço do Pod
Sleep 500ms
Type "seatrials ssh lab-cp"
Enter
Wait+Screen /user@lab-cp/
Sleep 600ms
Type "k exec -n shop deploy/web -- wget -qO- -T 3 orders"
Enter
Wait+Screen /exit code/
Sleep 2.5s
Type "k get endpointslices -n shop"
Enter
Wait /\$$/
Sleep 3.5s

# en: Try the Pod without the Service
# pt: Experimenta o Pod sem o Service
Type "ip=$(k get pod -n shop -l app=orders -o jsonpath='{.items[0].status.podIP}')"
Enter
Wait /\$$/
Sleep 500ms
Type "k exec -n shop deploy/web -- wget -qO- -T 3 $ip | grep title"
Enter
Wait+Screen /Welcome/
Sleep 1s

# en: The Pod answers. Only the address of the Service fails: that is kube-proxy.
# pt: O Pod responde. Só falha o endereço do Service: isso é o kube-proxy.
Sleep 5s
Ctrl+L
Sleep 300ms

# en: 2. Look at kube-proxy, and read its log
# pt: 2. Olha para o kube-proxy, e lê o log
Type "k get pods -n kube-system -l k8s-app=kube-proxy"
Enter
Wait /\$$/
Sleep 2.5s
Type "k logs -n kube-system -l k8s-app=kube-proxy --tail=1"
Enter
Wait /\$$/
Sleep 1s

# en: Its mode is iptable, which does not exist. The right one is iptables.
# pt: O modo é iptable, que não existe. O certo é iptables.
Sleep 5s
Ctrl+L
Sleep 300ms

# en: 3. Correct the ConfigMap, and start the Pods again to read it
# pt: 3. Corrige o ConfigMap, e reinicia os Pods para o lerem
Type "k edit configmap kube-proxy -n kube-system"
Enter
Wait+Screen /apiVersion/
Sleep 1s
Type@110ms "/mode: iptable$"
Enter
Sleep 1.2s
Type@110ms "As"
Escape
Sleep 1.2s
Type@110ms ":wq"
Enter
Wait /\$$/
Sleep 1s
Type "k rollout restart daemonset kube-proxy -n kube-system"
Enter
Wait /\$$/
Sleep 1s
Type "k rollout status daemonset kube-proxy -n kube-system"
Enter
Wait+Screen /successfully/
Sleep 2s
Hide
Type@1ms "sleep 5; clear"
Enter
Sleep 1s
Wait@600s /\$$/
Sleep 300ms
Show
Sleep 300ms

# en: 4. Confirm: the Service answers
# pt: 4. Confirma: o Service responde
Type "k get pods -n kube-system -l k8s-app=kube-proxy"
Enter
Wait /\$$/
Sleep 2.5s
Type "k exec -n shop deploy/web -- wget -qO- -T 3 orders | grep title"
Enter
Wait+Screen /Welcome/
Sleep 4s
Sleep 2s
