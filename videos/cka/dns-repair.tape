# The solution of the task dns-repair.
# task: dns-repair

# en: 1. CoreDNS answers the questions of the Pods. It has no Pods itself.
# pt: 1. O CoreDNS responde às perguntas dos Pods. Ele próprio não tem Pods.
Sleep 500ms
Type "seatrials ssh lab-cp"
Enter
Wait+Screen /user@lab-cp/
Sleep 600ms
Type "k get deployment coredns -n kube-system"
Enter
Wait /\$$/
Sleep 4s

# en: Give it 2 Pods again
# pt: Dá-lhe outra vez 2 Pods
Type "k scale deployment coredns -n kube-system --replicas=2"
Enter
Wait /\$$/
Sleep 1s
Type "k rollout status deployment coredns -n kube-system"
Enter
Wait+Screen /successfully/
Sleep 2s
Ctrl+L
Sleep 300ms
Hide
Type@1ms "sleep 5; clear"
Enter
Sleep 1s
Wait@600s /\$$/
Sleep 300ms
Show
Sleep 300ms

# en: 2. Names outside the cluster work, and names of Services do not
# pt: 2. Os nomes de fora do cluster funcionam, e os dos Services não
Type "k exec -n shop deploy/client -- nslookup kubernetes.io | tail -4"
Enter
Wait /\$$/
Sleep 2.5s
Type "k exec -n shop deploy/client -- nslookup web.shop.svc.cluster.local"
Enter
Wait /\$$/
Sleep 4s
Ctrl+L
Sleep 300ms

# en: 3. Compare the domain of CoreDNS with the one that the Pods use
# pt: 3. Compara o domínio do CoreDNS com o que os Pods usam
Type "k get configmap coredns -n kube-system -o yaml | grep cluster"
Enter
Wait /\$$/
Sleep 2.5s
Type "k exec -n shop deploy/client -- cat /etc/resolv.conf"
Enter
Wait /\$$/
Sleep 4.5s

# en: It must be cluster.local. Then restart CoreDNS.
# pt: Tem de ser cluster.local. Depois reinicia o CoreDNS.
Type "k edit configmap coredns -n kube-system"
Enter
Wait+Screen /apiVersion/
Sleep 800ms
Type@60ms ":set paste"
Enter
Sleep 300ms
Type@90ms "/cluster.lan"
Enter
Sleep 900ms
Type@90ms "cE"
Type@90ms "cluster.local"
Escape
Sleep 900ms
Sleep 1.5s
Type@110ms ":wq"
Enter
Wait /\$$/
Sleep 1s
Type "k rollout restart deployment coredns -n kube-system"
Enter
Wait /\$$/
Sleep 1s
Type "k rollout status deployment coredns -n kube-system"
Enter
Wait+Screen /successfully/
Sleep 2s
Hide
Type@1ms "sleep 8; clear"
Enter
Sleep 1s
Wait@600s /\$$/
Sleep 300ms
Show
Sleep 300ms

# en: 4. Confirm: the Service has an address
# pt: 4. Confirma: o Service tem um endereço
Type "k exec -n shop deploy/client -- nslookup web.shop.svc.cluster.local"
Enter
Wait /\$$/
Sleep 4s
Sleep 2s
