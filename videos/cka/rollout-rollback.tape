# The solution of the task rollout-rollback.
# task: rollout-rollback

# en: 1. The update does not finish. See why.
# pt: 1. A atualização não acaba. Vê porquê.
Sleep 500ms
Type "seatrials ssh lab-cp"
Enter
Wait+Screen /user@lab-cp/
Sleep 600ms
Type "k rollout status deployment/web -n shop --timeout=5s"
Enter
Wait+Screen /timed out/
Sleep 2.5s
Type "k get pods -n shop"
Enter
Wait /\$$/
Sleep 2.5s

# en: The new image does not exist. The old Pods still run.
# pt: A imagem nova não existe. Os Pods antigos continuam a correr.
Sleep 4s

# en: 2. Look at the history, and at the image of revision 1
# pt: 2. Vê o histórico, e a imagem da revisão 1
Type "k rollout history deployment/web -n shop"
Enter
Wait /\$$/
Sleep 2.5s
Type "k rollout history deployment/web -n shop --revision=1 | grep Image"
Enter
Wait /\$$/
Sleep 3s
Ctrl+L
Sleep 300ms

# en: 3. Go back one revision
# pt: 3. Volta uma revisão atrás
Type "k rollout undo deployment/web -n shop"
Enter
Wait /\$$/
Sleep 1s
Type "k rollout status deployment/web -n shop"
Enter
Wait+Screen /successfully/
Sleep 2.5s

# en: 4. Change the strategy: never fewer than 3 Pods ready
# pt: 4. Muda a estratégia: nunca menos de 3 Pods prontos
Type "k edit deployment web -n shop"
Enter
Wait+Screen /apiVersion/
Sleep 800ms
Type@60ms ":set paste"
Enter
Sleep 300ms
Type@90ms "/maxSurge"
Enter
Sleep 900ms
Type@90ms "WC"
Type@90ms "1"
Escape
Sleep 900ms
Type@90ms "/maxUnavailable"
Enter
Sleep 900ms
Type@90ms "WC"
Type@90ms "0"
Escape
Sleep 900ms
Sleep 1.5s
Type@110ms ":wq"
Enter
Wait /\$$/
Sleep 1s

# en: 5. Confirm: the old image, and 3 Pods ready
# pt: 5. Confirma: a imagem antiga, e 3 Pods prontos
Type "k get deployment web -n shop -o wide"
Enter
Wait /\$$/
Sleep 2.5s
Type "k describe deployment web -n shop | grep StrategyType -A2"
Enter
Wait /\$$/
Sleep 4s
Sleep 2s
