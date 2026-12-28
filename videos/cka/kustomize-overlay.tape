# The solution of the task kustomize-overlay.
# task: kustomize-overlay

# en: 1. Look at the base
# pt: 1. Vê a base
Sleep 500ms
Type "seatrials ssh lab-cp"
Enter
Wait+Screen /user@lab-cp/
Sleep 600ms
Type "k kustomize /opt/shop/base | grep -E '^kind|name:|replicas|image'"
Enter
Wait /\$$/
Sleep 4s
Ctrl+L
Sleep 300ms

# en: 2. The overlay says only what is different
# pt: 2. O overlay diz só o que é diferente
Type "mkdir -p /opt/shop/overlays/production"
Enter
Wait /\$$/
Sleep 500ms
Type "cd /opt/shop/overlays/production"
Enter
Wait /\$$/
Sleep 500ms
Type "vim kustomization.yaml"
Enter
Wait+Screen /New/
Sleep 600ms
Type@60ms ":set paste"
Enter
Sleep 300ms
Type "i"
Type@8ms "apiVersion: kustomize.config.k8s.io/v1beta1"
Enter
Type@8ms "kind: Kustomization"
Enter
Type@8ms "namespace: production"
Enter
Type@8ms "resources:"
Enter
Type@8ms "  - ../../base"
Enter
Type@8ms "replicas:"
Enter
Type@8ms "  - name: web"
Enter
Type@8ms "    count: 3"
Enter
Type@8ms "images:"
Enter
Type@8ms "  - name: nginx"
Enter
Type@8ms "    newTag: stable-alpine"
Sleep 2.5s
Escape
Sleep 500ms
Type@110ms ":wq"
Enter
Wait /\$$/
Sleep 700ms

# en: 3. Read the result before you apply it
# pt: 3. Lê o resultado antes de o aplicares
Type "k kustomize . | grep -E '^kind|namespace|replicas|image'"
Enter
Wait /\$$/
Sleep 4s
Type "k apply -k ."
Enter
Wait+Screen /deployment.apps/
Sleep 1.5s
Type "k rollout status deployment/web -n production"
Enter
Wait+Screen /successfully/
Sleep 1.5s

# en: 4. Confirm: 3 Pods, with the new image
# pt: 4. Confirma: 3 Pods, com a imagem nova
Type "k get deployment web -n production -o wide"
Enter
Wait /\$$/
Sleep 4s
Sleep 2s
