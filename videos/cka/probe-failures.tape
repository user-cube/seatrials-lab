# The solution of the task probe-failures.
# task: probe-failures

# en: 1. The Service does not answer. Look at its Pods.
# pt: 1. O Service não responde. Olha para os Pods dele.
Sleep 500ms
Type "seatrials ssh lab-cp"
Enter
Wait+Screen /user@lab-cp/
Sleep 600ms
Type "k exec -n shop deploy/client -- wget -qO- -T 2 web"
Enter
Wait+Screen /exit code/
Sleep 2.5s
Type "k get pods -n shop -l app=web"
Enter
Wait /\$$/
Sleep 1s

# en: The Pods are not ready, so the Service sends them no traffic. They also restart.
# pt: Os Pods não estão prontos, e o Service não lhes envia tráfego. E reiniciam.
Sleep 5s

# en: 2. Read the events. With more than one Pod, add --show-events.
# pt: 2. Lê os eventos. Com mais de um Pod, junta --show-events.
Type "k describe pod -n shop -l app=web --show-events | grep 'probe failed' | cut -c1-200"
Enter
Wait+Screen /refused/
Sleep 1s

# en: Readiness asks for a page that does not exist. Liveness uses a wrong port.
# pt: A readiness pede uma página que não existe. A liveness usa a porta errada.
Sleep 6s
Ctrl+L
Sleep 300ms

# en: 3. Correct both: port 80 for liveness, and the path / for readiness
# pt: 3. Corrige as duas: porta 80 na liveness, e o caminho / na readiness
Type "k edit deployment web -n shop"
Enter
Wait+Screen /apiVersion/
Sleep 1s
Type@110ms "/8080$"
Enter
Sleep 1.2s
Type@110ms "cw"
Type@110ms "80"
Escape
Sleep 1.2s
Type@110ms "/healthz$"
Enter
Sleep 1.2s
Type@110ms "D"
Type@110ms ":wq"
Enter
Wait /\$$/
Sleep 1s
Type "k rollout status deployment/web -n shop"
Enter
Wait+Screen /successfully/
Sleep 2s
Hide
Type@1ms "sleep 45; clear"
Enter
Sleep 1s
Wait@600s /\$$/
Sleep 300ms
Show
Sleep 300ms

# en: 4. Confirm: the Service answers, and the Pods do not restart
# pt: 4. Confirma: o Service responde, e os Pods não reiniciam
Type "k exec -n shop deploy/client -- wget -qO- -T 2 web | grep title"
Enter
Wait+Screen /Welcome/
Sleep 2.5s
Type "k get pods -n shop -l app=web"
Enter
Wait /\$$/
Sleep 4s
Sleep 2s
