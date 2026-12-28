# The tutorial, from the menu to the end.

# en: Open the tool. The first time, the menu starts at the tutorial.
# pt: Abre a ferramenta. Na primeira vez, o menu começa no tutorial.
Sleep 700ms
Type "seatrials"
Sleep 400ms
Enter
Wait+Screen /Start here/
Sleep 3.5s
# en: The tool creates two machines with Kubernetes. The ship shows the progress.
# pt: A ferramenta cria duas máquinas com Kubernetes. O navio mostra o progresso.
Enter
Sleep 5s
Hide
Wait+Screen /Wait for the cluster +[0-9]+s · [3-9]/
Show
# en: In the port, the crane unloads the containers that are ready. The wait is cut.
# pt: No porto, a grua descarrega os contentores que estão prontos. A espera foi cortada.
Sleep 10s
Hide
Wait+Screen /Tutorial 1/
Sleep 12s
Show
# en: This is a task. The blue note says what to do next.
# pt: Isto é uma tarefa. A nota azul diz o que fazer a seguir.
Sleep 6s
# en: The C key checks your work, and says what is missing
# pt: A tecla C verifica o teu trabalho, e diz o que falta
Type "c"
Wait+Screen /Tutorial 2/
Sleep 5s
# en: The solution opens one step at a time
# pt: A solução abre um passo de cada vez
Type "3"
Sleep 2s
Right
Sleep 1.2s
Enter
Wait+Screen /Tutorial 3/
Sleep 4.5s
# en: The O key opens a shell in a machine. Do the task there.
# pt: A tecla O abre uma shell numa máquina. Faz a tarefa aí.
Type "o"
Sleep 1.5s
Type "1"
Sleep 300ms
Hide
Wait+Screen /user@lab-cp/
Ctrl+L
Sleep 400ms
Show
Sleep 600ms
Type "kubectl scale deployment web -n shop --replicas=3"
Enter
Wait+Screen /scaled/
Sleep 2.5s
Type "kubectl get pods -n shop"
Enter
Sleep 3s
Type "exit"
Enter
Wait+Screen /Tutorial 4/
# en: Check again: every check passes, and the task is solved
# pt: Verifica outra vez: está tudo certo, e a tarefa fica resolvida
Sleep 2.5s
Type "c"
Wait+Screen /Tutorial 5/
Sleep 5s
# en: Now choose an exam. The tasks work in the same way.
# pt: Agora escolhe um exame. As tarefas funcionam da mesma forma.
Sleep 4s
