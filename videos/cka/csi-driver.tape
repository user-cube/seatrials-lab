# The solution of the task csi-driver.
# task: csi-driver

# en: 1. The Pods wait for a claim, and there is no driver for NFS
# pt: 1. Os Pods esperam por um pedido, e não há driver para NFS
Sleep 500ms
Type "seatrials ssh lab-cp"
Enter
Wait+Screen /user@lab-cp/
Sleep 600ms
Type "k get pods -n web"
Enter
Wait /\$$/
Sleep 2.5s
Type "k get pvc -n web"
Enter
Wait /\$$/
Sleep 2.5s
Type "k get csidrivers"
Enter
Wait /\$$/
Sleep 4s
Ctrl+L
Sleep 300ms

# en: 2. Install the driver with Helm
# pt: 2. Instala o driver com o Helm
Type "helm repo add csi-driver-nfs https://raw.githubusercontent.com/kubernetes-csi/csi-driver-nfs/master/charts"
Enter
Wait+Screen /has been added/
Sleep 1s
Type "helm install csi-driver-nfs csi-driver-nfs/csi-driver-nfs --version 4.13.6 -n kube-system | grep STATUS"
Enter
Wait+Screen /deployed/
Sleep 2s
Hide
Type@1ms "kubectl wait pods -n kube-system -l app.kubernetes.io/instance=csi-driver-nfs --for=condition=Ready --timeout=600s; clear"
Enter
Sleep 1s
Wait@600s /\$$/
Sleep 300ms
Show
Sleep 300ms

# en: It has a Pod on each node, and a controller that creates the volumes
# pt: Tem um Pod em cada nó, e um controlador que cria os volumes
Type "k get pods -n kube-system -l app.kubernetes.io/instance=csi-driver-nfs"
Enter
Wait /\$$/
Sleep 2.5s
Type "k get csinodes"
Enter
Wait /\$$/
Sleep 4s
Ctrl+L
Sleep 300ms

# en: 3. The class uses the driver. ReadWriteMany is for Pods on many nodes.
# pt: 3. A classe usa o driver. O ReadWriteMany é para Pods em vários nós.
Type "vim shared.yaml"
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
Type@8ms "  name: shared"
Enter
Type@8ms "provisioner: nfs.csi.k8s.io"
Enter
Type@8ms "parameters:"
Enter
Type@8ms "  server: 10.110.0.11"
Enter
Type@8ms "  share: /srv/nfs"
Enter
Type@8ms "---"
Enter
Type@8ms "apiVersion: v1"
Enter
Type@8ms "kind: PersistentVolumeClaim"
Enter
Type@8ms "metadata:"
Enter
Type@8ms "  name: reports"
Enter
Type@8ms "  namespace: web"
Enter
Type@8ms "spec:"
Enter
Type@8ms "  accessModes: [ReadWriteMany]"
Enter
Type@8ms "  storageClassName: shared"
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
Type "k apply -f shared.yaml"
Enter
Wait+Screen /reports created/
Sleep 1.5s
Hide
Type@1ms "kubectl rollout status deploy/reports -n web --timeout=600s; clear"
Enter
Sleep 1s
Wait@600s /\$$/
Sleep 300ms
Show
Sleep 300ms

# en: 4. Confirm: the claim is Bound, and one Pod runs on each node
# pt: 4. Confirma: o pedido está Bound, e corre um Pod em cada nó
Type "k get pvc -n web | cut -c1-95"
Enter
Wait /\$$/
Sleep 2.5s
Type "k get pods -n web -o wide | cut -c1-90"
Enter
Wait /\$$/
Sleep 4s
Sleep 2s
