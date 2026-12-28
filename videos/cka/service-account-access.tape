# The solution of the task service-account-access.
# task: service-account-access

# en: 1. Create the ServiceAccount in ci
# pt: 1. Cria a ServiceAccount no ci
Sleep 500ms
Type "seatrials ssh lab-cp"
Enter
Wait+Screen /user@lab-cp/
Sleep 600ms
Type "k create serviceaccount deployer -n ci"
Enter
Wait+Screen /created/
Sleep 2.5s

# en: 2. The access is for one namespace, so use a Role, in apps
# pt: 2. O acesso é para um só namespace, por isso usa uma Role, no apps
Type "k create role deployer -n apps --verb=get,list,watch,update,patch --resource=deployments.apps"
Enter
Wait+Screen /role.rbac/
Sleep 3.5s

# en: 3. Bind it. The account is written as namespace:name.
# pt: 3. Liga-a à conta. A conta escreve-se namespace:nome.
Type "k create rolebinding deployer -n apps --role=deployer --serviceaccount=ci:deployer"
Enter
Wait+Screen /rolebinding.rbac/
Sleep 3.5s
Ctrl+L
Sleep 300ms

# en: 4. Test it: it can change Deployments in apps
# pt: 4. Testa: pode alterar Deployments no apps
Type "k auth can-i patch deployments -n apps --as=system:serviceaccount:ci:deployer"
Enter
Wait /\$$/
Sleep 3s

# en: But it can not delete them, and it can do nothing in other namespaces
# pt: Mas não os pode apagar, nem fazer nada noutros namespaces
Type "k auth can-i delete deployments -n apps --as=system:serviceaccount:ci:deployer"
Enter
Wait /\$$/
Sleep 2.5s
Type "k auth can-i get deployments -n default --as=system:serviceaccount:ci:deployer"
Enter
Wait /\$$/
Sleep 4s
Sleep 2s
