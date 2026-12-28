# The solution of the task cluster-upgrade.
# task: cluster-upgrade

# en: 1. First kubeadm, on both nodes. Each version has its own repository.
# pt: 1. Primeiro o kubeadm, nos dois nós. Cada versão tem o seu repositório.
Sleep 500ms
Type "seatrials ssh lab-cp"
Enter
Wait+Screen /user@lab-cp/
Sleep 600ms
Type "k get nodes"
Enter
Wait /\$$/
Sleep 2s
Type "sudo sed -i 's#/v1.37/#/v1.38/#' /etc/apt/sources.list.d/kubernetes.list"
Enter
Wait /\$$/
Sleep 500ms
Type "sudo apt-get update | tail -1"
Enter
Sleep 1.5s
Hide
Wait@900s /\$$/
Sleep 300ms
Show
Sleep 500ms
Type "sudo apt-mark unhold kubeadm"
Enter
Wait /\$$/
Sleep 500ms
Type "sudo apt-get install -y kubeadm 2>&1 | grep 'Setting up'"
Enter
Sleep 1.5s
Hide
Wait@900s /\$$/
Sleep 300ms
Show
Sleep 500ms
Type "sudo apt-mark hold kubeadm"
Enter
Wait /\$$/
Sleep 500ms
Type "kubeadm version -o short"
Enter
Wait /\$$/
Sleep 2s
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

# en: The same on lab-w1. The waits are cut.
# pt: O mesmo no lab-w1. As esperas foram cortadas.
Type "sudo sed -i 's#/v1.37/#/v1.38/#' /etc/apt/sources.list.d/kubernetes.list"
Enter
Wait /\$$/
Sleep 500ms
Type "sudo apt-get update | tail -1"
Enter
Sleep 1.5s
Hide
Wait@900s /\$$/
Sleep 300ms
Show
Sleep 500ms
Type "sudo apt-mark unhold kubeadm"
Enter
Wait /\$$/
Sleep 500ms
Type "sudo apt-get install -y kubeadm 2>&1 | grep 'Setting up'"
Enter
Sleep 1.5s
Hide
Wait@900s /\$$/
Sleep 300ms
Show
Sleep 500ms
Type "sudo apt-mark hold kubeadm"
Enter
Wait /\$$/
Sleep 500ms
Type "kubeadm version -o short"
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

# en: 2. Upgrade the control plane. It takes some minutes, and the wait is cut.
# pt: 2. Atualiza o control plane. Demora alguns minutos, e a espera foi cortada.
Type "sudo kubeadm upgrade apply -y $(kubeadm version -o short) 2>&1 | tail -3"
Enter
Sleep 1.5s
Hide
Wait@900s /\$$/
Sleep 300ms
Show
Sleep 3s
Hide
Type@1ms "n=0; until [ $n = 10 ]; do if kubectl get --raw /readyz > /dev/null 2>&1; then n=$((n+1)); else n=0; fi; sleep 1; done; clear"
Enter
Sleep 1s
Wait@600s /\$$/
Sleep 300ms
Show
Sleep 300ms
Type "k get nodes"
Enter
Wait /\$$/
Sleep 1s

# en: The nodes still show 1.37: this is the version of the kubelet
# pt: Os nós ainda mostram 1.37: é a versão do kubelet
Sleep 4s
Ctrl+L
Sleep 300ms

# en: 3. Drain lab-cp, and upgrade its kubelet
# pt: 3. Esvazia o lab-cp, e atualiza o kubelet dele
Type "k drain lab-cp --ignore-daemonsets --delete-emptydir-data | tail -2"
Enter
Sleep 1.5s
Hide
Wait@900s /\$$/
Sleep 300ms
Show
Sleep 1.5s
Type "sudo apt-mark unhold kubelet kubectl"
Enter
Wait /\$$/
Sleep 500ms
Type "sudo apt-get install -y kubelet kubectl 2>&1 | grep 'Setting up'"
Enter
Sleep 1.5s
Hide
Wait@900s /\$$/
Sleep 300ms
Show
Sleep 500ms
Type "sudo apt-mark hold kubelet kubectl"
Enter
Wait /\$$/
Sleep 500ms
Type "sudo systemctl daemon-reload"
Enter
Wait /\$$/
Sleep 500ms
Type "sudo systemctl restart kubelet"
Enter
Wait /\$$/
Sleep 1s
Hide
Type@1ms "n=0; until [ $n = 10 ]; do if kubectl get --raw /readyz > /dev/null 2>&1; then n=$((n+1)); else n=0; fi; sleep 1; done; clear"
Enter
Sleep 1s
Wait@600s /\$$/
Sleep 300ms
Show
Sleep 300ms

# en: Let it accept Pods again
# pt: Deixa-o aceitar Pods outra vez
Type "k uncordon lab-cp"
Enter
Wait+Screen /uncordoned/
Sleep 2.5s
Type "k get nodes"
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

# en: 4. On the worker: first the configuration, with upgrade node
# pt: 4. No worker: primeiro a configuração, com upgrade node
Type "sudo kubeadm upgrade node 2>&1 | tail -2"
Enter
Sleep 1.5s
Hide
Wait@900s /\$$/
Sleep 300ms
Show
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

# en: Drain it from lab-cp
# pt: Esvazia-o a partir do lab-cp
Type "k drain lab-w1 --ignore-daemonsets --delete-emptydir-data | tail -2"
Enter
Sleep 1.5s
Hide
Wait@900s /\$$/
Sleep 300ms
Show
Sleep 1.5s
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

# en: Then its kubelet
# pt: Depois o kubelet dele
Type "sudo apt-mark unhold kubelet kubectl"
Enter
Wait /\$$/
Sleep 500ms
Type "sudo apt-get install -y kubelet kubectl 2>&1 | grep 'Setting up'"
Enter
Sleep 1.5s
Hide
Wait@900s /\$$/
Sleep 300ms
Show
Sleep 500ms
Type "sudo apt-mark hold kubelet kubectl"
Enter
Wait /\$$/
Sleep 500ms
Type "sudo systemctl daemon-reload"
Enter
Wait /\$$/
Sleep 500ms
Type "sudo systemctl restart kubelet"
Enter
Wait /\$$/
Sleep 1s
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
Type "k uncordon lab-w1"
Enter
Wait+Screen /uncordoned/
Sleep 1.5s
Hide
Type@1ms 'until [ "$(kubectl get deploy web -n shop -o jsonpath={.status.readyReplicas})" = 2 ] && [ "$(kubectl get nodes --no-headers | grep -w Ready | grep -c v1.38)" = 2 ]; do sleep 3; done; clear'
Enter
Sleep 1s
Wait@600s /\$$/
Sleep 300ms
Show
Sleep 300ms

# en: 5. Confirm: both nodes are Ready on 1.38, and the application runs
# pt: 5. Confirma: os dois nós estão Ready na 1.38, e a aplicação corre
Type "k get nodes"
Enter
Wait /\$$/
Sleep 2.5s
Type "k get pods -n shop"
Enter
Wait /\$$/
Sleep 4s
Sleep 2s
