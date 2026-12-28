# The solution of the task helm-upgrade.
# task: helm-upgrade

# en: 1. Look at the version of the release, and at its own values
# pt: 1. Vê a versão da release, e os valores próprios dela
Sleep 500ms
Type "seatrials ssh lab-cp"
Enter
Wait+Screen /user@lab-cp/
Sleep 600ms
Type "helm list -n web -o yaml | grep -E 'chart|revision|status'"
Enter
Wait /\$$/
Sleep 2.5s
Type "helm get values portal -n web"
Enter
Wait /\$$/
Sleep 4s

# en: 2. Add the repository, and look for the version
# pt: 2. Adiciona o repositório, e procura a versão
Type "helm repo add podinfo https://stefanprodan.github.io/podinfo"
Enter
Wait+Screen /has been added/
Sleep 1s
Type "helm repo update"
Enter
Wait+Screen /Complete/
Sleep 1s
Type 'helm search repo podinfo/podinfo --versions | grep -E "NAME|6.17.0" | cut -c1-90'
Enter
Wait /\$$/
Sleep 3s
Ctrl+L
Sleep 300ms

# en: 3. Upgrade, and keep the other values of the release
# pt: 3. Atualiza, e mantém os outros valores da release
Type "helm upgrade portal podinfo/podinfo -n web --version 6.17.0 --reset-then-reuse-values --set replicaCount=2 | grep -E 'STATUS|REVISION'"
Enter
Wait+Screen /deployed/
Sleep 4s
Hide
Type@1ms "kubectl rollout status deploy/portal-podinfo -n web --timeout=600s; clear"
Enter
Sleep 1s
Wait@600s /\$$/
Sleep 300ms
Show
Sleep 300ms

# en: 4. Confirm: the new version, the same values, and 2 Pods
# pt: 4. Confirma: a versão nova, os mesmos valores, e 2 Pods
Type "helm list -n web -o yaml | grep -E 'chart|revision|status'"
Enter
Wait /\$$/
Sleep 2.5s
Type "helm get values portal -n web"
Enter
Wait /\$$/
Sleep 2.5s
Type "k get pods -n web"
Enter
Wait /\$$/
Sleep 4s
Sleep 2s
