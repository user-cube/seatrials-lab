# The solution of the task pods-pending.
# task: pods-pending

# en: 1. Ask why the Pods wait
# pt: 1. Pergunta porque é que os Pods esperam
Sleep 500ms
Type "seatrials ssh lab-cp"
Enter
Wait+Screen /user@lab-cp/
Sleep 600ms
Type "k get pods -n shop"
Enter
Wait /\$$/
Sleep 2.5s
Type "k describe pods -n shop --show-events | grep FailedScheduling | tail -1"
Enter
Wait /\$$/
Sleep 1s

# en: One node has too little CPU, and the other one has a taint
# pt: A um nó falta CPU, e o outro tem um taint
Sleep 4.5s

# en: 2. See how much CPU is reserved on lab-w1, and who reserves it
# pt: 2. Vê quanto CPU está reservado no lab-w1, e quem o reserva
Type "k describe node lab-w1 | grep -A4 'Allocated resources'"
Enter
Wait /\$$/
Sleep 3s
Type "k describe node lab-w1 | grep -E 'CPU Requests|report' | cut -c1-95"
Enter
Wait /\$$/
Sleep 1s

# en: The scheduler counts what the Pods ask for, and not what they use
# pt: O scheduler conta o que os Pods pedem, e não o que usam
Sleep 5s
Ctrl+L
Sleep 300ms

# en: 3. Lower the request of report. Only the CPU changes.
# pt: 3. Baixa o pedido do report. Só muda o CPU.
Type "k set resources deployment report -n batch --requests=cpu=50m"
Enter
Wait /\$$/
Sleep 1s
Type "k rollout status deployment/report -n batch"
Enter
Wait+Screen /successfully/
Sleep 2s
Hide
Type@1ms 'kubectl rollout status deploy/checkout -n shop --timeout=300s; until [ "$(kubectl get pods -n batch --no-headers | wc -l)" = 2 ]; do sleep 2; done; clear'
Enter
Sleep 1s
Wait@600s /\$$/
Sleep 300ms
Show
Sleep 300ms

# en: 4. Confirm: checkout has its 2 Pods, and report did not lose any
# pt: 4. Confirma: o checkout tem os 2 Pods, e o report não perdeu nenhum
Type "k get pods -n shop"
Enter
Wait /\$$/
Sleep 2.5s
Type "k get pods -n batch"
Enter
Wait /\$$/
Sleep 2.5s
Type "k describe node lab-w1 | grep -A4 'Allocated resources'"
Enter
Wait /\$$/
Sleep 4s
Sleep 2s
