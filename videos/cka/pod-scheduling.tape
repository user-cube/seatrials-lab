# The solution of the task pod-scheduling.
# task: pod-scheduling

# en: 1. Ask why the Pods wait
# pt: 1. Pergunta porque é que os Pods esperam
Sleep 500ms
Type "seatrials ssh lab-cp"
Enter
Wait+Screen /user@lab-cp/
Sleep 600ms
Type "k get pods -n batch"
Enter
Wait /\$$/
Sleep 2.5s
Type "k describe pods -n batch --show-events | grep FailedScheduling | tail -1"
Enter
Wait /\$$/
Sleep 1s

# en: No node accepts them: each one has a taint that they do not tolerate
# pt: Nenhum nó os aceita: cada um tem um taint que eles não toleram
Sleep 4.5s

# en: 2. There is a second problem: lab-w1 has 2 CPUs, and each Pod asks for 4
# pt: 2. Há um segundo problema: o lab-w1 tem 2 CPUs, e cada Pod pede 4
Type "k describe node lab-w1 | grep Taints"
Enter
Wait /\$$/
Sleep 2.5s
Type `k get node lab-w1 -o jsonpath='{.status.allocatable.cpu}{"\n"}'`
Enter
Wait /\$$/
Sleep 2.5s
Type "k describe deployment report -n batch | grep -A2 Requests"
Enter
Wait /\$$/
Sleep 4s
Ctrl+L
Sleep 300ms

# en: 3. Lower the request, set the memory limit, and add a toleration
# pt: 3. Baixa o pedido, define o limite de memória, e junta uma toleration
Type "k edit deployment report -n batch"
Enter
Wait+Screen /apiVersion/
Sleep 800ms
Type@60ms ":set paste"
Enter
Sleep 300ms
Type@90ms '/cpu: "4"'
Enter
Sleep 900ms
Type@90ms "WC"
Type@90ms "250m"
Escape
Sleep 900ms
Type@90ms "jo"
Type@8ms "          limits:"
Enter
Type@8ms "            memory: 256Mi"
Sleep 1s
Escape
Sleep 900ms
Type@90ms "/nodeSelector:"
Enter
Sleep 900ms
Type@90ms "O"
Type@8ms "      tolerations:"
Enter
Type@8ms "      - key: dedicated"
Enter
Type@8ms "        operator: Equal"
Enter
Type@8ms "        value: reports"
Enter
Type@8ms "        effect: NoSchedule"
Sleep 1s
Escape
Sleep 900ms
Sleep 1.5s
Type@110ms ":wq"
Enter
Wait /\$$/
Sleep 1s
Type "k rollout status deployment/report -n batch"
Enter
Wait+Screen /successfully/
Sleep 2.5s

# en: 4. Confirm: both Pods run on lab-w1
# pt: 4. Confirma: os dois Pods correm no lab-w1
Type "k get pods -n batch -o wide | cut -c1-90"
Enter
Wait /\$$/
Sleep 4s
Sleep 2s
