# The solution of the task node-not-ready.
# task: node-not-ready

# en: 1. Look at the node, from lab-cp
# pt: 1. Olha para o nó, a partir do lab-cp
Sleep 700ms
Type "seatrials ssh lab-cp"
Enter
Wait+Screen /user@lab-cp/
Sleep 600ms
Type "k get nodes"
Enter
Wait+Screen /NotReady/
Sleep 1.5s
Type "k describe node lab-w1 | grep -m1 'Ready '"
Enter
Wait+Screen /stopped/
# en: The kubelet stopped sending the state of the node, so look at it first
# pt: O kubelet deixou de enviar o estado do nó, por isso é o primeiro a ver
Sleep 4.5s
Type "exit"
Enter
Sleep 800ms
# en: 2. The broken kubelet is the one of lab-w1
# pt: 2. O kubelet avariado é o do lab-w1
Type "clear"
Enter
Type "seatrials ssh lab-w1"
Enter
Wait+Screen /user@lab-w1/
Sleep 600ms
Type "systemctl status kubelet | head -5"
Enter
Wait+Screen /Active:/
# en: It is stopped, and disabled at boot
# pt: Está parado, e desativado no arranque
Sleep 4s
# en: Enable it, so that it also starts after a restart of the node
# pt: Ativa-o, para que também arranque depois de o nó reiniciar
Type "sudo systemctl enable --now kubelet"
Enter
Sleep 3s
# en: 3. It stops again after each start. The log says why.
# pt: 3. Volta a parar depois de cada arranque. O log diz porquê.
Type "sudo journalctl -u kubelet -o cat | grep failed | tail -1"
Enter
Wait+Screen /ca-cert.crt/
Sleep 4.5s
Type "ls /etc/kubernetes/pki"
Enter
# en: The file is called ca.crt, and not ca-cert.crt
# pt: O ficheiro chama-se ca.crt, e não ca-cert.crt
Sleep 4s
# en: 4. Correct the path in the configuration of the kubelet
# pt: 4. Corrige o caminho na configuração do kubelet
Type "sudo vim /var/lib/kubelet/config.yaml"
Enter
Wait+Screen /clientCAFile/
Sleep 1s
Type@120ms "/ca-cert"
Enter
Sleep 1.5s
Type@150ms "cW"
Type@120ms "ca.crt"
Escape
Sleep 2s
Type@120ms ":wq"
Enter
Sleep 800ms
Type "sudo systemctl restart kubelet"
Enter
Sleep 2.5s
Type "systemctl is-active kubelet; systemctl is-enabled kubelet"
Enter
Wait+Screen /\nactive/
Sleep 2.5s
Type "exit"
Enter
Sleep 600ms
Hide
Sleep 15s
Show
# en: 5. Confirm on lab-cp: the node is Ready, and the Deployment has its 2 Pods
# pt: 5. Confirma no lab-cp: o nó está Ready, e o Deployment tem os 2 Pods
Type "clear"
Enter
Type "seatrials ssh lab-cp"
Enter
Wait+Screen /user@lab-cp/
Sleep 500ms
Type "k get nodes"
Enter
Wait+Screen /lab-w1 +Ready/
Sleep 2s
Type "k get deployment web -n shop"
Enter
Wait+Screen /2\/2/
Sleep 5s
