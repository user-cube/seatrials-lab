# The solution of the task api-server-down.
# task: api-server-down

# en: 1. kubectl does not work, so look at the containers with crictl
# pt: 1. O kubectl não funciona, por isso vê os contentores com o crictl
Sleep 500ms
Type "seatrials ssh lab-cp"
Enter
Wait+Screen /user@lab-cp/
Sleep 600ms
Type "k get nodes 2>&1 | tail -1"
Enter
Wait+Screen /refused/
Sleep 1.5s
Type "sudo crictl ps -a | grep -E 'STATE|apiserver|scheduler|etcd' | cut -c1-90"
Enter
Wait /\$$/
Sleep 2.5s

# en: The scheduler stopped. The API server runs, but does not answer. etcd runs.
# pt: O scheduler parou. O API server corre, mas não responde. O etcd está a correr.
Sleep 4s
Ctrl+L
Sleep 300ms
Hide
Type@1ms "until sudo crictl logs $(sudo crictl ps -a -q --name kube-apiserver | head -1) 2>&1 | grep -q refused; do sleep 1; done; clear"
Enter
Sleep 1s
Wait@600s /\$$/
Sleep 300ms
Show
Sleep 300ms

# en: 2. Read the log of the last container of the API server
# pt: 2. Lê o log do último contentor do API server
Type "sudo crictl logs $(sudo crictl ps -a -q --name kube-apiserver | head -1) 2>&1 | grep -o 'dial tcp.*' | tail -1"
Enter
Wait /\$$/
Sleep 4s

# en: It can not connect to etcd on port 2389. Compare the ports.
# pt: Não consegue ligar ao etcd na porta 2389. Compara as portas.
Type "sudo grep listen-client-urls /etc/kubernetes/manifests/etcd.yaml"
Enter
Wait /\$$/
Sleep 2.5s
Type "sudo grep etcd-servers /etc/kubernetes/manifests/kube-apiserver.yaml"
Enter
Wait /\$$/
Sleep 4s

# en: etcd uses 2379. Correct the file, and the kubelet starts the Pod again.
# pt: O etcd usa a 2379. Corrige o ficheiro, e o kubelet arranca o Pod outra vez.
Type "sudo vim /etc/kubernetes/manifests/kube-apiserver.yaml"
Enter
Wait+Screen /apiVersion/
Sleep 1s
Type@110ms "/2389"
Enter
Sleep 1.2s
Type@110ms "cw"
Type@110ms "2379"
Escape
Sleep 1.2s
Type@110ms ":wq"
Enter
Wait /\$$/
Sleep 1s
Hide
Type@1ms "until kubectl get --raw /readyz > /dev/null 2>&1; do sleep 2; done; sleep 5; clear"
Enter
Sleep 1s
Wait@600s /\$$/
Sleep 300ms
Show
Sleep 300ms

# en: 3. kubectl works again after about 1 minute. The Pods are still Pending.
# pt: 3. O kubectl volta a funcionar após cerca de 1 minuto. Os Pods continuam Pending.
Type "k get pods -n shop"
Enter
Wait /\$$/
Sleep 2.5s
Type "k get pods -n kube-system -l tier=control-plane"
Enter
Wait /\$$/
Sleep 2.5s

# en: The scheduler is not ready, so nobody chooses a node for the Pods
# pt: O scheduler não está pronto, por isso ninguém escolhe um nó para os Pods
Sleep 3s
Type "k logs -n kube-system kube-scheduler-lab-cp | tail -1"
Enter
Wait /\$$/
Sleep 3.5s
Type "ls /etc/kubernetes"
Enter
Wait /\$$/
Sleep 3s
Ctrl+L
Sleep 300ms

# en: Its kubeconfig is called scheduler.conf, and not scheduler.yaml
# pt: O kubeconfig chama-se scheduler.conf, e não scheduler.yaml
Type "sudo vim /etc/kubernetes/manifests/kube-scheduler.yaml"
Enter
Wait+Screen /apiVersion/
Sleep 1s
Type@110ms "/scheduler.yaml"
Enter
Sleep 1.2s
Type@110ms "cW"
Type@110ms "scheduler.conf"
Escape
Sleep 1.2s
Type@110ms ":wq"
Enter
Wait /\$$/
Sleep 1s
Hide
Type@1ms 'until [ "$(kubectl get deploy web -n shop -o jsonpath={.status.readyReplicas})" = 2 ] && [ "$(kubectl get pods -n kube-system -l tier=control-plane --no-headers | grep -c 1/1)" = 4 ]; do sleep 2; done; clear'
Enter
Sleep 1s
Wait@600s /\$$/
Sleep 300ms
Show
Sleep 300ms

# en: 4. Confirm: every component is ready, and the Pods run
# pt: 4. Confirma: todos os componentes estão prontos, e os Pods correm
Type "k get pods -n kube-system -l tier=control-plane"
Enter
Wait /\$$/
Sleep 2.5s
Type "k get pods -n shop"
Enter
Wait /\$$/
Sleep 4s
Sleep 2s
