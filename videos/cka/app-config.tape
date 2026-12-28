# The solution of the task app-config.
# task: app-config

# en: 1. Create the Secret
# pt: 1. Cria o Secret
Sleep 500ms
Type "seatrials ssh lab-cp"
Enter
Wait+Screen /user@lab-cp/
Sleep 600ms
Type "k create secret generic api-secret -n shop --from-literal=token=s3a-trials-42"
Enter
Wait+Screen /created/
Sleep 2.5s

# en: The ConfigMap already exists. The Deployment needs only the key mode.
# pt: O ConfigMap já existe. O Deployment só precisa da chave mode.
Type "k get configmap api-config -n shop -o yaml | head -4"
Enter
Wait /\$$/
Sleep 4s
Ctrl+L
Sleep 300ms

# en: 2. Add the variable, the volume, and the place where the container sees it
# pt: 2. Junta a variável, o volume, e o sítio onde o contentor o vê
Type "k edit deployment api -n shop"
Enter
Wait+Screen /apiVersion/
Sleep 800ms
Type@60ms ":set paste"
Enter
Sleep 300ms
Type@90ms "/resources: {}"
Enter
Sleep 900ms
Type@90ms "o"
Type@8ms "        env:"
Enter
Type@8ms "        - name: MODE"
Enter
Type@8ms "          valueFrom:"
Enter
Type@8ms "            configMapKeyRef:"
Enter
Type@8ms "              name: api-config"
Enter
Type@8ms "              key: mode"
Enter
Type@8ms "        volumeMounts:"
Enter
Type@8ms "        - name: token"
Enter
Type@8ms "          mountPath: /etc/api"
Enter
Type@8ms "          readOnly: true"
Sleep 1s
Escape
Sleep 900ms
Type@90ms "/dnsPolicy"
Enter
Sleep 900ms
Type@90ms "O"
Type@8ms "      volumes:"
Enter
Type@8ms "      - name: token"
Enter
Type@8ms "        secret:"
Enter
Type@8ms "          secretName: api-secret"
Sleep 1s
Escape
Sleep 900ms
Sleep 1.5s
Type@110ms ":wq"
Enter
Wait /\$$/
Sleep 1s
Type "k rollout status deployment/api -n shop"
Enter
Wait+Screen /successfully/
Sleep 2.5s

# en: 3. Confirm: the variable and the file are in the container
# pt: 3. Confirma: a variável e o ficheiro estão no contentor
Type "k exec -n shop deploy/api -- printenv MODE"
Enter
Wait /\$$/
Sleep 2.5s
Type "k exec -n shop deploy/api -- cat /etc/api/token; echo"
Enter
Wait /\$$/
Sleep 4s
Sleep 2s
