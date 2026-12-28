# The solution of the task node-agent.
# task: node-agent

# en: 1. The control plane has a taint, so the Pods need a toleration
# pt: 1. O control plane tem um taint, por isso os Pods precisam de uma toleration
Sleep 500ms
Type "seatrials ssh lab-cp"
Enter
Wait+Screen /user@lab-cp/
Sleep 600ms
Type "k describe nodes | grep -E '^Name:|^Taints:'"
Enter
Wait /\$$/
Sleep 4s

# en: 2. Create the PriorityClass
# pt: 2. Cria a PriorityClass
Type "k create priorityclass node-agent --value=100000"
Enter
Wait+Screen /created/
Sleep 2.5s

# en: 3. Write the DaemonSet. The init container and nginx share one volume.
# pt: 3. Escreve o DaemonSet. O init container e o nginx partilham um volume.
Type "vim agent.yaml"
Enter
Wait+Screen /New/
Sleep 600ms
Type@60ms ":set paste"
Enter
Sleep 300ms
Type "i"
Type@8ms "apiVersion: apps/v1"
Enter
Type@8ms "kind: DaemonSet"
Enter
Type@8ms "metadata:"
Enter
Type@8ms "  name: agent"
Enter
Type@8ms "  namespace: monitoring"
Enter
Type@8ms "spec:"
Enter
Type@8ms "  selector:"
Enter
Type@8ms "    matchLabels:"
Enter
Type@8ms "      app: agent"
Enter
Type@8ms "  template:"
Enter
Type@8ms "    metadata:"
Enter
Type@8ms "      labels:"
Enter
Type@8ms "        app: agent"
Enter
Type@8ms "    spec:"
Enter
Type@8ms "      priorityClassName: node-agent"
Enter
Type@8ms "      tolerations:"
Enter
Type@8ms "        - key: node-role.kubernetes.io/control-plane"
Enter
Type@8ms "          operator: Exists"
Enter
Type@8ms "          effect: NoSchedule"
Enter
Type@8ms "      initContainers:"
Enter
Type@8ms "        - name: page"
Enter
Type@8ms "          image: busybox:1.37"
Enter
Type@8ms `          command: ["sh", "-c", "echo 'agent ready' > /work/index.html"]`
Enter
Type@8ms "          volumeMounts:"
Enter
Type@8ms "            - name: page"
Enter
Type@8ms "              mountPath: /work"
Enter
Type@8ms "      containers:"
Enter
Type@8ms "        - name: agent"
Enter
Type@8ms "          image: nginx:alpine"
Enter
Type@8ms "          ports:"
Enter
Type@8ms "            - containerPort: 80"
Enter
Type@8ms "          volumeMounts:"
Enter
Type@8ms "            - name: page"
Enter
Type@8ms "              mountPath: /usr/share/nginx/html"
Enter
Type@8ms "      volumes:"
Enter
Type@8ms "        - name: page"
Enter
Type@8ms "          emptyDir: {}"
Sleep 2.5s
Escape
Sleep 500ms
Type@110ms ":wq"
Enter
Wait /\$$/
Sleep 700ms
Type "k apply -f agent.yaml"
Enter
Wait+Screen /created/
Sleep 1s
Type "k rollout status daemonset/agent -n monitoring"
Enter
Wait+Screen /successfully/
Sleep 1.5s
Ctrl+L
Sleep 300ms

# en: 4. Confirm: one Pod on each node, and each one serves the page
# pt: 4. Confirma: um Pod em cada nó, e cada um serve a página
Type "k get pods -n monitoring -o wide | cut -c1-90"
Enter
Wait /\$$/
Sleep 2.5s
Type "for ip in $(k get pods -n monitoring -o jsonpath='{.items[*].status.podIP}'); do curl http://$ip/; done"
Enter
Wait /\$$/
Sleep 4s
Sleep 2s
