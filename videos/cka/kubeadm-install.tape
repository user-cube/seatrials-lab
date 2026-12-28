# The solution of the task kubeadm-install.
# task: kubeadm-install

# en: 1. Prepare the node: kernel modules, and let it forward traffic
# pt: 1. Prepara o nó: módulos do kernel, e deixa-o encaminhar tráfego
Sleep 500ms
Type "seatrials ssh lab-cp"
Enter
Wait+Screen /user@lab-cp/
Sleep 600ms
Type "printf 'overlay\nbr_netfilter\n' | sudo tee /etc/modules-load.d/k8s.conf"
Enter
Wait /\$$/
Sleep 800ms
Type "sudo modprobe -a overlay br_netfilter"
Enter
Wait /\$$/
Sleep 800ms
Type "printf 'net.ipv4.ip_forward = 1\nnet.bridge.bridge-nf-call-iptables = 1\nnet.bridge.bridge-nf-call-ip6tables = 1\n' | sudo tee /etc/sysctl.d/k8s.conf"
Enter
Wait /\$$/
Sleep 1s
Type "sudo sysctl --system > /dev/null"
Enter
Wait /\$$/
Sleep 1.5s
Ctrl+L
Sleep 300ms

# en: Install containerd, with the systemd cgroup driver. The waits are cut.
# pt: Instala o containerd, com o driver de cgroup systemd. As esperas foram cortadas.
Type "sudo apt-get update | tail -1; sudo apt-get install -y curl gpg containerd 2>&1 | grep 'Setting up containerd'"
Enter
Sleep 1.5s
Hide
Wait@900s /\$$/
Sleep 300ms
Show
Sleep 1s
Type "sudo mkdir -p /etc/containerd; containerd config default | sed 's/SystemdCgroup = false/SystemdCgroup = true/' | sudo tee /etc/containerd/config.toml > /dev/null"
Enter
Wait /\$$/
Sleep 1.5s
Type "sudo systemctl restart containerd"
Enter
Wait /\$$/
Sleep 1.5s
Ctrl+L
Sleep 300ms

# en: Add the repository of the version, and install the tools
# pt: Junta o repositório da versão, e instala as ferramentas
Type "sudo mkdir -p -m 755 /etc/apt/keyrings; curl -fsSL https://pkgs.k8s.io/core:/stable:/v1.37/deb/Release.key | sudo gpg --dearmor -o /etc/apt/keyrings/kubernetes-apt-keyring.gpg"
Enter
Wait /\$$/
Sleep 1.5s
Type "echo 'deb [signed-by=/etc/apt/keyrings/kubernetes-apt-keyring.gpg] https://pkgs.k8s.io/core:/stable:/v1.37/deb/ /' | sudo tee /etc/apt/sources.list.d/kubernetes.list"
Enter
Wait /\$$/
Sleep 1s
Type "sudo apt-get update | tail -1; sudo apt-get install -y kubelet kubeadm kubectl 2>&1 | grep 'Setting up kube'"
Enter
Sleep 1.5s
Hide
Wait@900s /\$$/
Sleep 300ms
Show
Sleep 1s
Type "sudo apt-mark hold kubelet kubeadm kubectl"
Enter
Wait /\$$/
Sleep 2s
Type "exit"
Enter
Wait />$/
Sleep 500ms
Type "clear"
Enter
Type "seatrials ssh lab-w1"
Enter
Wait+Screen /user@lab-w1/
Sleep 600ms

# en: Do all of this on lab-w1 too. This part is cut.
# pt: Faz tudo isto também no lab-w1. Esta parte foi cortada.
Sleep 2s
Hide
Type@1ms "printf 'overlay\nbr_netfilter\n' | sudo tee /etc/modules-load.d/k8s.conf && sudo modprobe -a overlay br_netfilter && printf 'net.ipv4.ip_forward = 1\nnet.bridge.bridge-nf-call-iptables = 1\nnet.bridge.bridge-nf-call-ip6tables = 1\n' | sudo tee /etc/sysctl.d/k8s.conf && sudo sysctl --system > /dev/null && sudo apt-get update | tail -1 && sudo apt-get install -y curl gpg containerd 2>&1 | grep 'Setting up containerd' && sudo mkdir -p /etc/containerd && containerd config default | sed 's/SystemdCgroup = false/SystemdCgroup = true/' | sudo tee /etc/containerd/config.toml > /dev/null && sudo systemctl restart containerd && sudo mkdir -p -m 755 /etc/apt/keyrings && curl -fsSL https://pkgs.k8s.io/core:/stable:/v1.37/deb/Release.key | sudo gpg --dearmor -o /etc/apt/keyrings/kubernetes-apt-keyring.gpg && echo 'deb [signed-by=/etc/apt/keyrings/kubernetes-apt-keyring.gpg] https://pkgs.k8s.io/core:/stable:/v1.37/deb/ /' | sudo tee /etc/apt/sources.list.d/kubernetes.list && sudo apt-get update | tail -1 && sudo apt-get install -y kubelet kubeadm kubectl 2>&1 | grep 'Setting up kube' && sudo apt-mark hold kubelet kubeadm kubectl; clear"
Enter
Sleep 1s
Wait@600s /\$$/
Sleep 300ms
Show
Sleep 300ms
Type "kubeadm version -o short"
Enter
Wait /\$$/
Sleep 2.5s
Type "exit"
Enter
Wait />$/
Sleep 500ms
Type "clear"
Enter
Type "seatrials ssh lab-cp"
Enter
Wait+Screen /user@lab-cp/
Sleep 600ms

# en: 2. Create the control plane, with the address and the Pod network of the task
# pt: 2. Cria o control plane, com o endereço e a rede dos Pods da tarefa
Type "sudo kubeadm init --apiserver-advertise-address=10.110.0.11 --pod-network-cidr=10.244.0.0/16 2>&1 | grep successfully"
Enter
Sleep 1.5s
Hide
Wait@900s /\$$/
Sleep 300ms
Show
Sleep 3s

# en: Set up kubectl for your user
# pt: Configura o kubectl para o teu utilizador
Type "mkdir -p $HOME/.kube"
Enter
Wait /\$$/
Sleep 300ms
Type "sudo cp /etc/kubernetes/admin.conf $HOME/.kube/config"
Enter
Wait /\$$/
Sleep 300ms
Type "sudo chown $(id -u):$(id -g) $HOME/.kube/config"
Enter
Wait /\$$/
Sleep 1s
Ctrl+L
Sleep 300ms

# en: 3. Install a network plugin. The nodes are not Ready without one.
# pt: 3. Instala um plugin de rede. Sem ele, os nós não ficam Ready.
Type "kubectl apply -f https://raw.githubusercontent.com/projectcalico/calico/v3.33.1/manifests/calico.yaml | tail -3"
Enter
Wait /\$$/
Sleep 2.5s

# en: 4. Print the join command
# pt: 4. Mostra o comando join
Type "kubeadm token create --print-join-command | tee join.txt"
Enter
Wait+Screen /discovery/
Sleep 4s
Type "exit"
Enter
Wait />$/
Sleep 500ms
Type "clear"
Enter
Hide
Type@1ms `J=$(seatrials ssh lab-cp -- cat join.txt | tr -d '\r'); seatrials ssh lab-w1 -- sh -c "echo '$J' > join.txt"; clear`
Enter
Sleep 1s
Wait@60s />$/
Sleep 300ms
Show
Type "seatrials ssh lab-w1"
Enter
Wait+Screen /user@lab-w1/
Sleep 600ms

# en: Run it on lab-w1 with sudo. Here it is in a file.
# pt: Corre-o no lab-w1 com sudo. Aqui está num ficheiro.
Type 'sudo $(cat join.txt) 2>&1 | grep -A1 "has joined"'
Enter
Sleep 1.5s
Hide
Wait@900s /\$$/
Sleep 300ms
Show
Sleep 3s
Type "exit"
Enter
Wait />$/
Sleep 500ms
Type "clear"
Enter
Type "seatrials ssh lab-cp"
Enter
Wait+Screen /user@lab-cp/
Sleep 600ms
Hide
Type@1ms 'until [ "$(kubectl get nodes --no-headers | grep -cw Ready)" = 2 ] && [ "$(kubectl get deploy coredns -n kube-system -o jsonpath={.status.readyReplicas})" = 2 ] && ! kubectl get pods -A --no-headers | grep -qE " 0/1 "; do sleep 3; done; clear'
Enter
Sleep 1s
Wait@600s /\$$/
Sleep 300ms
Show
Sleep 300ms

# en: 5. Confirm: both nodes are Ready, and the Pods run
# pt: 5. Confirma: os dois nós estão Ready, e os Pods correm
Type "kubectl get nodes"
Enter
Wait /\$$/
Sleep 2.5s
Type "kubectl get pods -A"
Enter
Wait /\$$/
Sleep 4.5s
Sleep 2s
