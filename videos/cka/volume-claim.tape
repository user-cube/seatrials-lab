# The solution of the task volume-claim.
# task: volume-claim

# en: 1. Compare the volume with the claim
# pt: 1. Compara o volume com o pedido
Sleep 500ms
Type "seatrials ssh lab-cp"
Enter
Wait+Screen /user@lab-cp/
Sleep 600ms
Type "k get pv site-pv | cut -c1-100"
Enter
Wait /\$$/
Sleep 2.5s
Type "k get pvc site -n web -o yaml | grep -A8 '^spec:'"
Enter
Wait /\$$/
Sleep 1s

# en: The class, the access mode and the size are all different
# pt: A classe, o modo de acesso e o tamanho são todos diferentes
Sleep 5s

# en: 2. Most of a claim can not change, so create it again
# pt: 2. Quase nada num pedido pode mudar, por isso cria-o outra vez
Type "k delete pvc site -n web"
Enter
Wait+Screen /deleted/
Sleep 1.5s
Ctrl+L
Sleep 300ms
Type "vim site-pvc.yaml"
Enter
Wait+Screen /New/
Sleep 600ms
Type@60ms ":set paste"
Enter
Sleep 300ms
Type "i"
Type@8ms "apiVersion: v1"
Enter
Type@8ms "kind: PersistentVolumeClaim"
Enter
Type@8ms "metadata:"
Enter
Type@8ms "  name: site"
Enter
Type@8ms "  namespace: web"
Enter
Type@8ms "spec:"
Enter
Type@8ms "  accessModes: [ReadWriteOnce]"
Enter
Type@8ms "  storageClassName: manual"
Enter
Type@8ms "  resources:"
Enter
Type@8ms "    requests:"
Enter
Type@8ms "      storage: 1Gi"
Sleep 2.5s
Escape
Sleep 500ms
Type@110ms ":wq"
Enter
Wait /\$$/
Sleep 700ms
Type "k apply -f site-pvc.yaml"
Enter
Wait+Screen /created/
Sleep 1.5s
Type "k get pvc site -n web | cut -c1-90"
Enter
Wait /\$$/
Sleep 3s
Ctrl+L
Sleep 300ms

# en: 3. Create the Pod with this claim
# pt: 3. Cria o Pod com este pedido
Type "vim site-pod.yaml"
Enter
Wait+Screen /New/
Sleep 600ms
Type@60ms ":set paste"
Enter
Sleep 300ms
Type "i"
Type@8ms "apiVersion: v1"
Enter
Type@8ms "kind: Pod"
Enter
Type@8ms "metadata:"
Enter
Type@8ms "  name: site"
Enter
Type@8ms "  namespace: web"
Enter
Type@8ms "spec:"
Enter
Type@8ms "  containers:"
Enter
Type@8ms "    - name: nginx"
Enter
Type@8ms "      image: nginx:alpine"
Enter
Type@8ms "      volumeMounts:"
Enter
Type@8ms "        - name: site"
Enter
Type@8ms "          mountPath: /usr/share/nginx/html"
Enter
Type@8ms "  volumes:"
Enter
Type@8ms "    - name: site"
Enter
Type@8ms "      persistentVolumeClaim:"
Enter
Type@8ms "        claimName: site"
Sleep 2.5s
Escape
Sleep 500ms
Type@110ms ":wq"
Enter
Wait /\$$/
Sleep 700ms
Type "k apply -f site-pod.yaml"
Enter
Wait+Screen /created/
Sleep 1.5s
Hide
Type@1ms "kubectl wait pod/site -n web --for=condition=Ready --timeout=300s; clear"
Enter
Sleep 1s
Wait@600s /\$$/
Sleep 300ms
Show
Sleep 300ms

# en: 4. Confirm: the Pod serves the page of the volume
# pt: 4. Confirma: o Pod serve a página do volume
Type "k get pod site -n web"
Enter
Wait /\$$/
Sleep 2.5s
Type "k exec -n web site -- wget -qO- localhost"
Enter
Wait /\$$/
Sleep 4s
Sleep 2s
