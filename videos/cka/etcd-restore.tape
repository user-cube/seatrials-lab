# The solution of the task etcd-restore.
# task: etcd-restore

# en: 1. The namespace shop is gone. Find how etcd runs.
# pt: 1. O namespace shop desapareceu. Descobre como corre o etcd.
Sleep 500ms
Type "seatrials ssh lab-cp"
Enter
Wait+Screen /user@lab-cp/
Sleep 600ms
Type "k get namespace shop"
Enter
Wait /\$$/
Sleep 1.5s
Type "sudo grep -E 'data-dir|listen-client|cert-file|key-file|trusted-ca' /etc/kubernetes/manifests/etcd.yaml"
Enter
Wait /\$$/
Sleep 5s
Ctrl+L
Sleep 300ms

# en: 2. Save the current state first, with the three files that you found
# pt: 2. Primeiro guarda o estado atual, com os três ficheiros que encontraste
Type "sudo etcdctl --endpoints=https://127.0.0.1:2379 --cacert=/etc/kubernetes/pki/etcd/ca.crt --cert=/etc/kubernetes/pki/etcd/server.crt --key=/etc/kubernetes/pki/etcd/server.key snapshot save /opt/backup/before-restore.db 2>&1 | grep -i 'saved at'"
Enter
Wait /\$$/
Sleep 2.5s
Type "sudo etcdutl snapshot status /opt/backup/before-restore.db -w table"
Enter
Wait /\$$/
Sleep 3s
Ctrl+L
Sleep 300ms

# en: 3. Stop the control plane: move its files out of the folder
# pt: 3. Para o control plane: tira os ficheiros da pasta
Type "sudo mkdir -p /root/manifests"
Enter
Wait /\$$/
Sleep 300ms
Type "sudo sh -c 'mv /etc/kubernetes/manifests/*.yaml /root/manifests/'"
Enter
Wait /\$$/
Sleep 1s
Hide
Type@1ms "while sudo crictl ps | grep -qE 'etcd|kube-apiserver'; do sleep 1; done; clear"
Enter
Sleep 1s
Wait@600s /\$$/
Sleep 300ms
Show
Sleep 300ms

# en: etcd and the API server are not in the list any more. Restore to a new folder.
# pt: O etcd e o API server já não estão na lista. Restaura para uma pasta nova.
Type "sudo crictl ps | cut -c1-90"
Enter
Wait /\$$/
Sleep 3s
Type "sudo etcdutl snapshot restore /opt/backup/etcd.db --data-dir /var/lib/etcd-restored --bump-revision 1000000000 --mark-compacted > /dev/null 2>&1; sudo ls /var/lib/etcd-restored"
Enter
Wait+Screen /member/
Sleep 3s
Ctrl+L
Sleep 300ms

# en: 4. Point the volume of etcd to the new folder. Change only this path.
# pt: 4. Aponta o volume do etcd para a pasta nova. Muda só este caminho.
Type "sudo vim /root/manifests/etcd.yaml"
Enter
Wait+Screen /apiVersion/
Sleep 800ms
Type@60ms ":set paste"
Enter
Sleep 300ms
Type@90ms "/path: .var.lib.etcd$"
Enter
Sleep 900ms
Type@90ms "A-restored"
Escape
Sleep 900ms
Sleep 1.5s
Type@110ms ":wq"
Enter
Wait /\$$/
Sleep 1s

# en: Put the files back, and restart the kubelet on both nodes
# pt: Põe os ficheiros de volta, e reinicia o kubelet nos dois nós
Type "sudo sh -c 'mv /root/manifests/*.yaml /etc/kubernetes/manifests/'"
Enter
Wait /\$$/
Sleep 1s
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
Type "seatrials ssh lab-w1"
Enter
Wait+Screen /user@lab-w1/
Sleep 600ms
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
Hide
Type@1ms 'until [ "$(kubectl get deploy web -n shop -o jsonpath={.status.readyReplicas} 2> /dev/null)" = 2 ]; do sleep 2; done; sleep 15; clear'
Enter
Sleep 1s
Wait@600s /\$$/
Sleep 300ms
Show
Sleep 300ms

# en: 5. After about 1 minute, the namespace is back with everything in it
# pt: 5. Após cerca de 1 minuto, o namespace está de volta com tudo lá dentro
Type "k get all,configmap -n shop"
Enter
Wait /\$$/
Sleep 4.5s
Sleep 2s
