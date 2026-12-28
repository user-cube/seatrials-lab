# The solution of the task network-policy.
# task: network-policy

# en: 1. api can not reach db. Look at the policy and at the labels.
# pt: 1. O api não chega ao db. Vê a política e as labels.
Sleep 500ms
Type "seatrials ssh lab-cp"
Enter
Wait+Screen /user@lab-cp/
Sleep 600ms
Type "k exec -n shop deploy/api -- wget -qO- -T 2 db"
Enter
Wait /\$$/
Sleep 2.5s
Type "k get networkpolicy -n shop"
Enter
Wait /\$$/
Sleep 2.5s
Type "k get pods -n shop -L app"
Enter
Wait /\$$/
Sleep 2.5s
Type "k get namespace monitoring --show-labels"
Enter
Wait /\$$/
Sleep 3.5s
Ctrl+L
Sleep 300ms

# en: 2. Policies add up, so a new one can open the way without a change to the first
# pt: 2. As políticas somam-se: uma nova abre o caminho sem mudar a primeira
Type "vim db-access.yaml"
Enter
Wait+Screen /New/
Sleep 600ms
Type@60ms ":set paste"
Enter
Sleep 300ms
Type "i"
Type@8ms "apiVersion: networking.k8s.io/v1"
Enter
Type@8ms "kind: NetworkPolicy"
Enter
Type@8ms "metadata:"
Enter
Type@8ms "  name: db-access"
Enter
Type@8ms "  namespace: shop"
Enter
Type@8ms "spec:"
Enter
Type@8ms "  podSelector:"
Enter
Type@8ms "    matchLabels:"
Enter
Type@8ms "      app: db"
Enter
Type@8ms "  policyTypes: [Ingress]"
Enter
Type@8ms "  ingress:"
Enter
Type@8ms "    - from:"
Enter
Type@8ms "        - podSelector:"
Enter
Type@8ms "            matchLabels:"
Enter
Type@8ms "              app: api"
Enter
Type@8ms "        - namespaceSelector:"
Enter
Type@8ms "            matchLabels:"
Enter
Type@8ms "              kubernetes.io/metadata.name: monitoring"
Enter
Type@8ms "      ports:"
Enter
Type@8ms "        - protocol: TCP"
Enter
Type@8ms "          port: 80"
Sleep 2.5s
Escape
Sleep 500ms
Type@110ms ":wq"
Enter
Wait /\$$/
Sleep 700ms

# en: Two items under from: either one is enough
# pt: Dois itens em from: basta um deles
Type "k apply -f db-access.yaml"
Enter
Wait+Screen /created/
Sleep 3s
Hide
Type@1ms "sleep 5; clear"
Enter
Sleep 1s
Wait@600s /\$$/
Sleep 300ms
Show
Sleep 300ms

# en: 3. Confirm: api and monitoring reach db
# pt: 3. Confirma: o api e o monitoring chegam ao db
Type "k exec -n shop deploy/api -- wget -qO- -T 2 db | grep title"
Enter
Wait+Screen /Welcome/
Sleep 2.5s
Type "k exec -n monitoring deploy/probe -- wget -qO- -T 2 db.shop | grep title"
Enter
Wait /\$$/
Sleep 3s

# en: web and the other namespaces still do not
# pt: O web e os outros namespaces continuam sem chegar
Type "k exec -n shop deploy/web -- wget -qO- -T 2 db"
Enter
Wait /\$$/
Sleep 2.5s
Type "k exec -n other deploy/probe -- wget -qO- -T 2 db.shop"
Enter
Wait /\$$/
Sleep 4s
Sleep 2s
