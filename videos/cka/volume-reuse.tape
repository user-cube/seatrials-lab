# The solution of the task volume-reuse.
# task: volume-reuse

# en: 1. The volume is Released: it still remembers the old claim
# pt: 1. O volume está Released: ainda se lembra do pedido antigo
Sleep 500ms
Type "seatrials ssh lab-cp"
Enter
Wait+Screen /user@lab-cp/
Sleep 600ms
Type "k get pv ledger-pv | cut -c1-100"
Enter
Wait /\$$/
Sleep 2.5s
Type "k get pv ledger-pv -o yaml | grep -A7 claimRef"
Enter
Wait /\$$/
Sleep 4.5s
Ctrl+L
Sleep 300ms

# en: 2. Remove that reference, and the volume is Available
# pt: 2. Tira essa referência, e o volume fica Available
Type `k patch pv ledger-pv --type=json -p '[{"op":"remove","path":"/spec/claimRef"}]'`
Enter
Wait+Screen /patched/
Sleep 1.5s
Type "k get pv ledger-pv | cut -c1-100"
Enter
Wait /\$$/
Sleep 3.5s
Ctrl+L
Sleep 300ms

# en: 3. Create the claim. volumeName asks for this volume.
# pt: 3. Cria o pedido. O volumeName pede este volume.
Type "vim ledger.yaml"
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
Type@8ms "  name: ledger"
Enter
Type@8ms "  namespace: shop"
Enter
Type@8ms "spec:"
Enter
Type@8ms "  accessModes: [ReadWriteOnce]"
Enter
Type@8ms "  storageClassName: manual"
Enter
Type@8ms "  volumeName: ledger-pv"
Enter
Type@8ms "  resources:"
Enter
Type@8ms "    requests:"
Enter
Type@8ms "      storage: 2Gi"
Sleep 2.5s
Escape
Sleep 500ms
Type@110ms ":wq"
Enter
Wait /\$$/
Sleep 700ms
Type "k apply -f ledger.yaml"
Enter
Wait+Screen /created/
Sleep 1.5s
Hide
Type@1ms "kubectl rollout status deploy/ledger -n shop --timeout=600s; clear"
Enter
Sleep 1s
Wait@600s /\$$/
Sleep 300ms
Show
Sleep 300ms

# en: 4. Confirm: the Pod started by itself, with the old data
# pt: 4. Confirma: o Pod arrancou sozinho, com os dados antigos
Type "k get pvc -n shop | cut -c1-90"
Enter
Wait /\$$/
Sleep 2.5s
Type "k get pods -n shop"
Enter
Wait /\$$/
Sleep 2.5s
Type "k exec -n shop deploy/ledger -- cat /usr/share/nginx/html/index.html"
Enter
Wait /\$$/
Sleep 4s
Sleep 2s
