# The solution of the task log-search.
# task: log-search

# en: 1. The Pod has two containers, and one restart
# pt: 1. O Pod tem dois contentores, e um reinício
Sleep 500ms
Type "seatrials ssh lab-cp"
Enter
Wait+Screen /user@lab-cp/
Sleep 600ms
Type "k get pod payments -n bank"
Enter
Wait /\$$/
Sleep 2.5s
Type "k describe pod payments -n bank | grep -A3 'Last State'"
Enter
Wait /\$$/
Sleep 3.5s

# en: 2. The current log of app has no error
# pt: 2. O log atual do app não tem nenhum erro
Type "k logs payments -n bank -c app"
Enter
Wait /\$$/
Sleep 3s

# en: Use --previous to read the container from before the restart
# pt: Usa --previous para ler o contentor de antes do reinício
Type "k logs payments -n bank -c app --previous"
Enter
Wait /\$$/
Sleep 3.5s

# en: Write the line in the file. sudo does not apply to >, so use sudo tee.
# pt: Escreve a linha no ficheiro. O sudo não se aplica ao >, por isso usa sudo tee.
Type "k logs payments -n bank -c app --previous | grep FATAL | sudo tee /opt/fatal.txt"
Enter
Wait /\$$/
Sleep 4s
Ctrl+L
Sleep 300ms

# en: 3. Do the same with the errors of proxy, without --previous
# pt: 3. Faz o mesmo com os erros do proxy, sem --previous
Type "k logs payments -n bank -c proxy | grep ERROR | sudo tee /opt/errors.txt"
Enter
Wait /\$$/
Sleep 4s
Ctrl+L
Sleep 300ms

# en: 4. Check both files. The number of errors changes each time.
# pt: 4. Verifica os dois ficheiros. O número de erros muda de cada vez.
Type "cat /opt/fatal.txt"
Enter
Wait /\$$/
Sleep 2.5s
Type "wc -l /opt/errors.txt"
Enter
Wait /\$$/
Sleep 4s
Sleep 2s
