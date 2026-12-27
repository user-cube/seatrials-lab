# A task from start to end, with the menu of the tool.

# en: Open the tool and choose the exam
# pt: Abre a ferramenta e escolhe o exame
Sleep 700ms
Type "seatrials"
Sleep 400ms
Enter
Wait+Screen /Experimental exams/
Sleep 2.2s
Enter
# en: Find a task by its name
# pt: Procura uma tarefa pelo nome
Wait+Screen /tasks solved/
Sleep 1.5s
Type "/"
Sleep 400ms
Type@110ms "not-ready"
Sleep 900ms
Enter
Sleep 500ms
# en: The tool creates the machines. The wait of 2 minutes is cut.
# pt: A ferramenta cria as máquinas. A espera de 2 minutos foi cortada.
Enter
Sleep 3.5s
Hide
Wait+Screen /IN PROGRESS/
Sleep 12s
Show
# en: Read the task: the node lab-w1 is NotReady
# pt: Lê a tarefa: o nó lab-w1 está NotReady
Sleep 5s
# en: The O key opens a shell in a node
# pt: A tecla O abre uma shell num nó
Type "o"
Sleep 1.3s
Type "1"
Sleep 300ms
Hide
Wait+Screen /user@lab-cp/
Ctrl+L
Sleep 400ms
Show
Sleep 600ms
Type "k get nodes"
Enter
Wait+Screen /NotReady/
Sleep 2s
Type "exit"
Enter
Wait+Screen /IN PROGRESS/
Sleep 900ms
# en: On lab-w1, the kubelet is stopped and disabled
# pt: No lab-w1, o kubelet está parado e desativado
Type "o"
Sleep 900ms
Type "2"
Sleep 300ms
Hide
Wait+Screen /user@lab-w1/
Ctrl+L
Sleep 400ms
Show
Sleep 600ms
Type "systemctl status kubelet | head -5"
Enter
Sleep 2.2s
# en: Enable it and start it. Then read the log.
# pt: Ativa-o e arranca-o. Depois lê o log.
Type "sudo systemctl enable --now kubelet"
Enter
Sleep 2s
Type "sudo journalctl -u kubelet -o cat | grep failed | tail -1"
Enter
# en: The log says that the path of a certificate is wrong
# pt: O log diz que o caminho de um certificado está errado
Sleep 3.5s
# en: Correct the path and restart the kubelet
# pt: Corrige o caminho e reinicia o kubelet
Type "sudo sed -i 's/ca-cert.crt/ca.crt/' /var/lib/kubelet/config.yaml"
Enter
Sleep 700ms
Type "sudo systemctl restart kubelet"
Enter
Sleep 1.2s
Type "exit"
Enter
Wait+Screen /IN PROGRESS/
Hide
Sleep 15s
Show
# en: The node needs a few seconds. Then the C key checks your work.
# pt: O nó precisa de alguns segundos. Depois, a tecla C verifica o teu trabalho.
Sleep 2.5s
Type "c"
Wait+Screen /SOLVED/
# en: Task solved: 8 of 8 points
# pt: Tarefa resolvida: 8 de 8 pontos
Sleep 5s
