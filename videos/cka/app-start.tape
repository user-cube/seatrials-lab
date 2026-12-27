# The solution of the task app-start.
# task: app-start

# en: 1. Look at the status of the Pods: each Deployment fails in its own way
# pt: 1. Olha para o estado dos Pods: cada Deployment falha à sua maneira
Sleep 500ms
Type "seatrials ssh lab-cp"
Enter
Wait+Screen /user@lab-cp/
Sleep 600ms
Type "k get pods -n shop"
Enter
Wait /\$$/
Sleep 4s

# en: 2. For CreateContainerConfigError, read the events of the Pods of api
# pt: 2. Para CreateContainerConfigError, lê os eventos dos Pods do api
Type "k describe pod -n shop -l app=api --show-events | grep -m1 'Error: '"
Enter
Wait+Screen /find key/
Sleep 4s

# en: The ConfigMap has database_host, and the Deployment asks for db_host
# pt: O ConfigMap tem database_host, e o Deployment pede db_host
Type "k get configmap api -n shop -o yaml | head -4"
Enter
Wait /\$$/
Sleep 3.5s

# en: The Deployment must not change, so add the key to the ConfigMap
# pt: O Deployment não pode mudar, por isso junta a chave ao ConfigMap
Type `k patch configmap api -n shop --type=merge -p '{"data":{"db_host":"db.shop.svc"}}'`
Enter
Wait+Screen /patched/
Sleep 1.5s
Hide
Type@1ms "kubectl rollout status deploy/api -n shop --timeout=300s; clear"
Enter
Sleep 1s
Wait@600s /\$$/
Sleep 300ms
Show
Sleep 300ms

# en: The Pods start by themselves, with the right value
# pt: Os Pods arrancam sozinhos, com o valor certo
Type "k get pods -n shop -l app=api"
Enter
Wait /\$$/
Sleep 2.5s
Type "k exec -n shop deploy/api -- printenv DB_HOST"
Enter
Wait /\$$/
Sleep 3s
Ctrl+L
Sleep 300ms

# en: 3. worker starts and stops again and again. See how its last run ended.
# pt: 3. O worker arranca e para repetidamente. Vê como acabou a última vez.
Type "k describe pod -n shop -l app=worker | grep -A3 'Last State'"
Enter
Wait /\$$/
Sleep 2.5s

# en: OOMKilled: it used more memory than its limit of 32Mi
# pt: OOMKilled: usou mais memória do que o limite de 32Mi
Sleep 4s

# en: Raise the limit, up to the maximum that the task allows
# pt: Sobe o limite, até ao máximo que a tarefa permite
Type "k set resources deployment worker -n shop --requests=memory=128Mi --limits=memory=128Mi"
Enter
Wait /\$$/
Sleep 1s
Type "k rollout status deployment/worker -n shop"
Enter
Wait+Screen /successfully/
Sleep 1.5s

# en: 4. Confirm: every Pod is ready
# pt: 4. Confirma: todos os Pods estão prontos
Type "k get deployments -n shop"
Enter
Wait /\$$/
Sleep 4s
Sleep 2s
