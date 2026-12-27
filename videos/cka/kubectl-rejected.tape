# The solution of the task kubectl-rejected.
# task: kubectl-rejected

# en: 1. Read the error
# pt: 1. Lê o erro
Sleep 500ms
Type "seatrials ssh lab-cp"
Enter
Wait+Screen /user@lab-cp/
Sleep 600ms
Type "k get nodes 2>&1 | tail -1"
Enter
Wait /\$$/
Sleep 1s

# en: The API server answers, but its certificate ended
# pt: O API server responde, mas o certificado dele expirou
Sleep 4s

# en: 2. Find which certificate ended
# pt: 2. Descobre que certificado expirou
Type "sudo kubeadm certs check-expiration 2> /dev/null | cut -c1-90"
Enter
Wait+Screen /invalid/
Sleep 1s

# en: Only apiserver is invalid. The others are valid for months.
# pt: Só o apiserver está inválido. Os outros são válidos durante meses.
Sleep 5s
Ctrl+L
Sleep 300ms

# en: 3. Renew it. The authority stays the same, so the kubeconfig files still work.
# pt: 3. Renova-o. A autoridade é a mesma, por isso os kubeconfig continuam a servir.
Type "sudo kubeadm certs renew apiserver 2> /dev/null"
Enter
Wait+Screen /renewed/
Sleep 3.5s

# en: 4. Stop the container, and the kubelet starts it with the new certificate
# pt: 4. Para o contentor, e o kubelet arranca-o com o certificado novo
Type "sudo crictl stop $(sudo crictl ps -q --name kube-apiserver)"
Enter
Wait /\$$/
Sleep 3s
Hide
Type@1ms 'until [ "$(kubectl get pods -n kube-system -l tier=control-plane --no-headers 2> /dev/null | grep -c 1/1)" = 4 ] && [ "$(kubectl get nodes --no-headers | grep -cw Ready)" = 2 ]; do sleep 3; done; clear'
Enter
Sleep 1s
Wait@600s /\$$/
Sleep 300ms
Show
Sleep 300ms

# en: 5. Confirm. It can take some minutes, and the wait is cut.
# pt: 5. Confirma. Pode demorar alguns minutos, e a espera foi cortada.
Type "k get nodes"
Enter
Wait /\$$/
Sleep 2.5s
Type "k get pods -n kube-system -l tier=control-plane"
Enter
Wait /\$$/
Sleep 2.5s
Type "sudo openssl x509 -in /etc/kubernetes/pki/apiserver.crt -noout -dates"
Enter
Wait /\$$/
Sleep 4s
Sleep 2s
