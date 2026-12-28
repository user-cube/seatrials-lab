# The solution of the task pod-connectivity.
# task: pod-connectivity

# en: 1. The client does not reach api. Try it without the Service too.
# pt: 1. O client não chega ao api. Experimenta também sem o Service.
Sleep 500ms
Type "seatrials ssh lab-cp"
Enter
Wait+Screen /user@lab-cp/
Sleep 600ms
Type "k get pods -n shop -o wide | cut -c1-90"
Enter
Wait /\$$/
Sleep 2.5s
Type "k exec -n shop deploy/client -- wget -qO- -T 3 api"
Enter
Wait /\$$/
Sleep 2.5s
Type "ip=$(k get pod -n shop -l app=api -o jsonpath='{.items[0].status.podIP}')"
Enter
Wait /\$$/
Sleep 500ms
Type "k exec -n shop deploy/client -- wget -qO- -T 3 $ip"
Enter
Wait /\$$/
Sleep 1s

# en: The address of the Pod fails too, so the problem is the network between the nodes
# pt: O endereço do Pod também falha: o problema é a rede entre os nós
Sleep 5s

# en: 2. A node must forward the packets of its Pods. Compare both nodes.
# pt: 2. Um nó tem de encaminhar os pacotes dos Pods. Compara os dois nós.
Type "sysctl net.ipv4.ip_forward"
Enter
Wait /\$$/
Sleep 3s
Type "exit"
Enter
Wait />$/
Sleep 500ms
Type "clear"
Enter
Type "seatrials ssh lab-w1"
Enter
Wait+Screen /user@lab-w1/
Sleep 600ms
Type "sysctl net.ipv4.ip_forward"
Enter
Wait /\$$/
Sleep 1s

# en: It is 1 on lab-cp, and 0 on lab-w1
# pt: É 1 no lab-cp, e 0 no lab-w1
Sleep 4s

# en: 3. Find the file that sets it. The last one, by name, wins.
# pt: 3. Procura o ficheiro que o define. Ganha o último, por ordem do nome.
Type "grep -r ip_forward /etc/sysctl.conf /etc/sysctl.d"
Enter
Wait /\$$/
Sleep 4.5s

# en: 4. Correct the file, and load all of them again
# pt: 4. Corrige o ficheiro, e carrega-os todos outra vez
Type "sudo vim /etc/sysctl.d/security-baseline.conf"
Enter
Wait+Screen /ip_forward/
Sleep 800ms
Type@60ms ":set paste"
Enter
Sleep 300ms
Type@90ms "/ip_forward"
Enter
Sleep 900ms
Type@90ms "$r1"
Sleep 1.5s
Type@110ms ":wq"
Enter
Wait /\$$/
Sleep 1s
Type "sudo sysctl --system 2> /dev/null | grep ip_forward"
Enter
Wait /\$$/
Sleep 2s
Type "sysctl net.ipv4.ip_forward"
Enter
Wait /\$$/
Sleep 2s
Type "exit"
Enter
Wait />$/
Sleep 500ms
Type "clear"
Enter
Type "seatrials ssh lab-cp"
Enter
Wait+Screen /user@lab-cp/
Sleep 600ms
Hide
Type@1ms "sleep 3; clear"
Enter
Sleep 1s
Wait@600s /\$$/
Sleep 300ms
Show
Sleep 300ms

# en: 5. Confirm: api answers
# pt: 5. Confirma: o api responde
Type "k exec -n shop deploy/client -- wget -qO- -T 3 api | grep title"
Enter
Wait+Screen /Welcome/
Sleep 4s
Sleep 2s
