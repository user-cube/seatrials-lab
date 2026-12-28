# The solution of the task operator-install.
# task: operator-install

# en: 1. Look at the manifests. The operator watches the wrong namespace.
# pt: 1. Vê os manifestos. O operador vigia o namespace errado.
Sleep 500ms
Type "seatrials ssh lab-cp"
Enter
Wait+Screen /user@lab-cp/
Sleep 600ms
Type "ls /opt/website-operator"
Enter
Wait /\$$/
Sleep 2.5s
Type 'grep -A1 "name: WATCH_NAMESPACE" /opt/website-operator/operator.yaml'
Enter
Wait /\$$/
Sleep 4s

# en: 2. Install it, and change the namespace
# pt: 2. Instala-o, e muda o namespace
Type "k apply -f /opt/website-operator/"
Enter
Wait+Screen /deployment.apps/
Sleep 1.5s
Type "k set env deployment/website-operator -n website-operator WATCH_NAMESPACE=sites"
Enter
Wait+Screen /env updated/
Sleep 1s
Type "k rollout status deployment/website-operator -n website-operator"
Enter
Wait+Screen /successfully/
Sleep 2s
Ctrl+L
Sleep 300ms
Hide
Type@1ms "until kubectl explain website.spec > /dev/null 2>&1; do sleep 2; done; clear"
Enter
Sleep 1s
Wait@600s /\$$/
Sleep 300ms
Show
Sleep 300ms

# en: 3. Ask the cluster for the fields of the new type
# pt: 3. Pergunta ao cluster quais são os campos do tipo novo
Type "k api-resources --api-group=web.example.com"
Enter
Wait /\$$/
Sleep 2.5s
Type "k explain website.spec --recursive"
Enter
Wait /\$$/
Sleep 4s
Ctrl+L
Sleep 300ms

# en: 4. Create the Website
# pt: 4. Cria o Website
Type "vim website.yaml"
Enter
Wait+Screen /New/
Sleep 600ms
Type@60ms ":set paste"
Enter
Sleep 300ms
Type "i"
Type@8ms "apiVersion: web.example.com/v1alpha1"
Enter
Type@8ms "kind: Website"
Enter
Type@8ms "metadata:"
Enter
Type@8ms "  name: docs"
Enter
Type@8ms "  namespace: sites"
Enter
Type@8ms "spec:"
Enter
Type@8ms "  replicas: 3"
Enter
Type@8ms "  page:"
Enter
Type@8ms "    title: Team documentation"
Sleep 2.5s
Escape
Sleep 500ms
Type@110ms ":wq"
Enter
Wait /\$$/
Sleep 700ms
Type "k apply -f website.yaml"
Enter
Wait+Screen /created/
Sleep 1.5s
Hide
Type@1ms "kubectl wait website/docs -n sites --for=jsonpath='{.status.readyReplicas}'=3 --timeout=300s; clear"
Enter
Sleep 1s
Wait@600s /\$$/
Sleep 300ms
Show
Sleep 300ms

# en: 5. Confirm: the operator made the Deployment and the Service
# pt: 5. Confirma: o operador fez o Deployment e o Service
Type "k get websites,deployments,services -n sites"
Enter
Wait /\$$/
Sleep 4s
Sleep 2s
