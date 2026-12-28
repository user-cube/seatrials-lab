# The solution of the task ha-control-plane.
# task: ha-control-plane

# en: 1. Create the first node, with a common address for all the API servers
# pt: 1. Cria o primeiro nó, com um endereço comum para todos os API servers
Sleep 500ms
Type "seatrials ssh lab-cp"
Enter
Wait+Screen /user@lab-cp/
Sleep 600ms
Type "sudo kubeadm init --control-plane-endpoint=k8s-api.lab:6443 --upload-certs --apiserver-advertise-address=10.110.0.11 --pod-network-cidr=10.244.0.0/16 2>&1 | tee init.txt | tail -19"
Enter
Sleep 1.5s
Hide
Wait@900s /\$$/
Sleep 300ms
Show
Sleep 1s

# en: The first join command is for control plane nodes. Keep it.
# pt: O primeiro comando join é para nós do control plane. Guarda-o.
Sleep 6s
Ctrl+L
Sleep 300ms

# en: Set up kubectl for your user
# pt: Configura o kubectl para o teu utilizador
Type "mkdir -p $HOME/.kube"
Enter
Wait /\$$/
Sleep 300ms
Type "sudo cp /etc/kubernetes/admin.conf $HOME/.kube/config"
Enter
Wait /\$$/
Sleep 300ms
Type "sudo chown $(id -u):$(id -g) $HOME/.kube/config"
Enter
Wait /\$$/
Sleep 1s

# en: 2. Install a network plugin
# pt: 2. Instala um plugin de rede
Type "k apply -f https://raw.githubusercontent.com/projectcalico/calico/v3.33.1/manifests/calico.yaml | tail -3"
Enter
Wait /\$$/
Sleep 2.5s
Hide
Type@1ms "(grep -m1 -A2 'kubeadm join' init.txt | tr -d '\\\n' | tr -s '\t ' ' '; echo ' --apiserver-advertise-address=10.110.0.12') > join.txt; kubectl wait node/lab-cp --for=condition=Ready --timeout=600s; clear"
Enter
Sleep 1s
Wait@600s /\$$/
Sleep 300ms
Show
Sleep 300ms
Type "exit"
Enter
Wait />$/
Sleep 500ms
Type "clear"
Enter
Hide
Type@1ms `J=$(seatrials ssh lab-cp -- cat join.txt | tr -d '\r'); seatrials ssh lab-w1 -- sh -c "echo '$J' > join.txt"; clear`
Enter
Sleep 1s
Wait@60s />$/
Sleep 300ms
Show
Type "seatrials ssh lab-w1"
Enter
Wait+Screen /user@lab-w1/
Sleep 600ms

# en: 3. Run it on lab-w1, with the address of this node at the end
# pt: 3. Corre-o no lab-w1, com o endereço deste nó no fim
Type "cat join.txt"
Enter
Wait /\$$/
Sleep 5s
Type 'sudo $(cat join.txt) 2>&1 | grep -A1 "has joined"'
Enter
Sleep 1.5s
Hide
Wait@900s /\$$/
Sleep 300ms
Show
Sleep 3s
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
Type@1ms 'until [ "$(kubectl get nodes --no-headers | grep -cw Ready)" = 2 ] && [ "$(kubectl get pods -n kube-system -l tier=control-plane --no-headers | grep -c 1/1)" = 8 ]; do sleep 3; done; clear'
Enter
Sleep 1s
Wait@600s /\$$/
Sleep 300ms
Show
Sleep 300ms

# en: 4. Confirm: both nodes are control planes, and each one has its etcd
# pt: 4. Confirma: os dois nós são control plane, e cada um tem o seu etcd
Type "k get nodes"
Enter
Wait /\$$/
Sleep 2.5s
Type "k get pods -n kube-system -l component=etcd -o wide | cut -c1-90"
Enter
Wait /\$$/
Sleep 4s
Sleep 2s
