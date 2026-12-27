# The solution of the task metrics-top.
# task: metrics-top

# en: 1. kubectl top does not work. Look at the metrics-server.
# pt: 1. O kubectl top não funciona. Olha para o metrics-server.
Sleep 500ms
Type "seatrials ssh lab-cp"
Enter
Wait+Screen /user@lab-cp/
Sleep 600ms
Type "k top nodes"
Enter
Wait /\$$/
Sleep 2.5s
Type "k get pods -n kube-system -l k8s-app=metrics-server"
Enter
Wait /\$$/
Sleep 2.5s
Type "k logs -n kube-system deploy/metrics-server | grep Failed | tail -1"
Enter
Wait+Screen /no such host/
Sleep 1s

# en: It looks for the nodes by their names, which the Pods can not resolve
# pt: Procura os nós pelo nome, que os Pods não conseguem resolver
Sleep 5s
Ctrl+L
Sleep 300ms

# en: 2. Use the IP addresses, and do not check the certificates of the kubelets
# pt: 2. Usa os endereços IP, e não verifiques os certificados dos kubelets
Type "k edit deployment metrics-server -n kube-system"
Enter
Wait+Screen /apiVersion/
Sleep 1s
Type@110ms "/Hostname$"
Enter
Sleep 1.2s
Type@110ms "cw"
Type@110ms "InternalIP"
Escape
Sleep 1.2s
Type@110ms "yypWC"
Type@110ms "--kubelet-insecure-tls"
Escape
Sleep 1.2s
Type@110ms ":wq"
Enter
Wait /\$$/
Sleep 1s

# en: Do this only in a lab. In production, sign the certificates of the kubelets.
# pt: Faz isto só num lab. Em produção, assina os certificados dos kubelets.
Type "k rollout status deployment/metrics-server -n kube-system"
Enter
Wait+Screen /successfully/
Sleep 2.5s
Hide
Type@1ms 'until [ "$(kubectl top nodes --no-headers 2> /dev/null | grep -vc unknown)" = 2 ] && kubectl top pods -n batch > /dev/null 2>&1; do sleep 3; done; sleep 20; clear'
Enter
Sleep 1s
Wait@600s /\$$/
Sleep 300ms
Show
Sleep 300ms

# en: 3. The first numbers take about 30 seconds. Then sort the Pods by CPU.
# pt: 3. Os primeiros números demoram cerca de 30 segundos. Depois ordena os Pods por CPU.
Type "k top nodes"
Enter
Wait /\$$/
Sleep 2.5s
Type "k top pods -n batch --sort-by=cpu"
Enter
Wait /\$$/
Sleep 3.5s

# en: 4. Write the first name in the file
# pt: 4. Escreve o primeiro nome no ficheiro
Type "k top pods -n batch --sort-by=cpu --no-headers | head -1 | awk '{print $1}' | sudo tee /opt/top-pod.txt"
Enter
Wait /\$$/
Sleep 4s
Sleep 2s
