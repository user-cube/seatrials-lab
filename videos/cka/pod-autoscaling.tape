# The solution of the task pod-autoscaling.
# task: pod-autoscaling

# en: 1. There are metrics, and the container asks for CPU. The HPA needs both.
# pt: 1. Há métricas, e o contentor pede CPU. O HPA precisa das duas coisas.
Sleep 500ms
Type "seatrials ssh lab-cp"
Enter
Wait+Screen /user@lab-cp/
Sleep 600ms
Type "k top pods -n front"
Enter
Wait /\$$/
Sleep 2.5s
Type "k describe deployment web -n front | grep -A2 Requests"
Enter
Wait /\$$/
Sleep 3.5s

# en: 2. Let kubectl write most of the file
# pt: 2. Deixa o kubectl escrever quase todo o ficheiro
Type "k autoscale deployment web -n front --min=2 --max=6 --cpu=60% --dry-run=client -o yaml > hpa.yaml"
Enter
Wait /\$$/
Sleep 2.5s

# en: Only behavior is missing: 60 seconds before it removes replicas
# pt: Só falta o behavior: 60 segundos antes de retirar réplicas
Type "vim hpa.yaml"
Enter
Wait+Screen /apiVersion/
Sleep 800ms
Type@60ms ":set paste"
Enter
Sleep 300ms
Type@90ms "/minReplicas"
Enter
Sleep 900ms
Type@90ms "o"
Type@8ms "  behavior:"
Enter
Type@8ms "    scaleDown:"
Enter
Type@8ms "      stabilizationWindowSeconds: 60"
Sleep 1s
Escape
Sleep 900ms
Sleep 1.5s
Type@110ms ":wq"
Enter
Wait /\$$/
Sleep 1s
Type "k apply -f hpa.yaml"
Enter
Wait+Screen /created/
Sleep 1.5s
Hide
Type@1ms `until [ -n "$(kubectl get hpa web -n front -o jsonpath='{.status.currentMetrics[0].resource.current.averageUtilization}')" ] && [ "$(kubectl get deploy web -n front -o jsonpath={.status.readyReplicas})" = 2 ]; do sleep 2; done; clear`
Enter
Sleep 1s
Wait@600s /\$$/
Sleep 300ms
Show
Sleep 300ms

# en: 3. After about 30 seconds, it knows the use, and there are 2 Pods
# pt: 3. Após cerca de 30 segundos, já sabe o uso, e há 2 Pods
Type "k get hpa -n front"
Enter
Wait /\$$/
Sleep 2.5s
Type "k get pods -n front"
Enter
Wait /\$$/
Sleep 4s
Sleep 2s
