# The solution of the task storage-class.
# task: storage-class

# en: 1. local-path is the default class
# pt: 1. A local-path é a classe por omissão
Sleep 500ms
Type "seatrials ssh lab-cp"
Enter
Wait+Screen /user@lab-cp/
Sleep 600ms
Type "k get storageclass"
Enter
Wait /\$$/
Sleep 4s

# en: 2. Write the new class. Retain keeps the volumes.
# pt: 2. Escreve a classe nova. O Retain mantém os volumes.
Type "vim class.yaml"
Enter
Wait+Screen /New/
Sleep 600ms
Type@60ms ":set paste"
Enter
Sleep 300ms
Type "i"
Type@8ms "apiVersion: storage.k8s.io/v1"
Enter
Type@8ms "kind: StorageClass"
Enter
Type@8ms "metadata:"
Enter
Type@8ms "  name: local-keep"
Enter
Type@8ms "  annotations:"
Enter
Type@8ms '    storageclass.kubernetes.io/is-default-class: "true"'
Enter
Type@8ms "provisioner: rancher.io/local-path"
Enter
Type@8ms "reclaimPolicy: Retain"
Enter
Type@8ms "volumeBindingMode: WaitForFirstConsumer"
Sleep 2.5s
Escape
Sleep 500ms
Type@110ms ":wq"
Enter
Wait /\$$/
Sleep 700ms
Type "k apply -f class.yaml"
Enter
Wait+Screen /created/
Sleep 2.5s
Type "k get storageclass"
Enter
Wait /\$$/
Sleep 1s

# en: Now there are two default classes
# pt: Agora há duas classes por omissão
Sleep 4s

# en: 3. Take the mark away from the old one
# pt: 3. Tira a marca à antiga
Type "k annotate storageclass local-path storageclass.kubernetes.io/is-default-class=false --overwrite"
Enter
Wait+Screen /annotated/
Sleep 2.5s

# en: 4. Confirm: only local-keep is the default
# pt: 4. Confirma: só a local-keep é a classe por omissão
Type "k get storageclass"
Enter
Wait /\$$/
Sleep 4s
Sleep 2s
