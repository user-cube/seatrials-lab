# The solution of the task pods-evicted.
# task: pods-evicted

# en: 1. The node evicts the Pods, and the new ones stay Pending
# pt: 1. O nó expulsa os Pods, e os novos ficam Pending
Sleep 500ms
Type "seatrials ssh lab-cp"
Enter
Wait+Screen /user@lab-cp/
Sleep 600ms
Type "k get pods -n shop"
Enter
Wait /\$$/
Sleep 3s
Type "k describe node lab-w1 | grep -m1 MemoryPressure"
Enter
Wait /\$$/
Sleep 1s

# en: 2. The node says that it has no memory left. Is it true?
# pt: 2. O nó diz que não tem memória livre. Será verdade?
Sleep 4s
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
Type "free -h"
Enter
Wait /\$$/
Sleep 1s

# en: A lot of memory is available, so the limit is wrong, and not the use
# pt: Há muita memória disponível, por isso o errado é o limite, e não o uso
Sleep 4.5s

# en: 3. Look at the limits in the configuration of the kubelet
# pt: 3. Vê os limites na configuração do kubelet
Type "sudo grep -A5 evictionHard /var/lib/kubelet/config.yaml"
Enter
Wait /\$$/
Sleep 1s

# en: It evicts Pods when less than 90% of the memory is free
# pt: Expulsa Pods quando há menos de 90% da memória livre
Sleep 4.5s

# en: 4. Change it to 100Mi, the default, and restart the kubelet
# pt: 4. Muda para 100Mi, o valor por omissão, e reinicia o kubelet
Type "sudo vim /var/lib/kubelet/config.yaml"
Enter
Wait+Screen /apiVersion/
Sleep 1s
Type@110ms "/90%"
Enter
Sleep 1.2s
Type@110ms "cW"
Type@110ms "100Mi"
Escape
Sleep 1.2s
Type@110ms ":wq"
Enter
Wait /\$$/
Sleep 1s
Type "sudo systemctl restart kubelet"
Enter
Wait /\$$/
Sleep 1.5s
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
Type@1ms 'until [ "$(kubectl get deploy web -n shop -o jsonpath={.status.readyReplicas})" = 2 ]; do sleep 2; done; clear'
Enter
Sleep 1s
Wait@600s /\$$/
Sleep 300ms
Show
Sleep 300ms

# en: 5. Confirm: no memory pressure, and two Pods run
# pt: 5. Confirma: não há falta de memória, e dois Pods correm
Type "k describe node lab-w1 | grep -m1 MemoryPressure"
Enter
Wait /\$$/
Sleep 2.5s
Type "k get pods -n shop"
Enter
Wait /\$$/
Sleep 2.5s

# en: The evicted Pods stay in the list. You can delete them.
# pt: Os Pods expulsos ficam na lista. Podes apagá-los.
Type "k delete pods -n shop --field-selector=status.phase=Succeeded"
Enter
Wait /\$$/
Sleep 2.5s
Type "k get pods -n shop"
Enter
Wait /\$$/
Sleep 4s
Sleep 2s
