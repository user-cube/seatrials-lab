# Find a Pod by its packets

When a packet leaves the cluster, the node changes the address of the Pod to its own. So look at the packet before that, at the interface of the Pod.

## 1. Watch the packets

On `lab-w1`:

```bash
sudo tcpdump -i any -nn -c 4 'udp and dst host 10.110.0.11'
```

- `-i any` listens on every interface
- `-nn` shows numbers, and not names
- `-c 4` stops after 4 packets

Each packet is there twice. On the interface of the Pod, `cali...`, it comes from an address `10.244...`. On `eth0`, it comes from the address of `lab-w1`. The number after `10.110.0.11.` is the port.

## 2. Write the port

On `lab-w1`, with your number in the place of `PORT`:

```bash
echo PORT | sudo tee /opt/port.txt
```

## 3. Find the Pod

On `lab-cp`, with the address `10.244...` in the place of `ADDRESS`:

```bash
kubectl get pods -n apps -o wide | grep -w ADDRESS
```

On `lab-w1`, with the name of the Pod in the place of `NAME`:

```bash
echo NAME | sudo tee /opt/pod.txt
```

The address, the port and the Pod change each time you start the task.

## 4. Save a capture

On `lab-w1`:

```bash
sudo tcpdump -i any -nn -c 6 -w - 'udp and dst host 10.110.0.11' | sudo tee /opt/capture.pcap > /dev/null
```

## 5. Confirm

On `lab-w1`:

```bash
sudo tcpdump -nn -r /opt/capture.pcap
cat /opt/port.txt /opt/pod.txt
```

The capture has 6 packets, all to `10.110.0.11` and the same port.

## Good to know

- To see what is inside each packet, add `-A` for text, or `-X` for text and numbers.
- `-w` writes the packets to a file, and `-r` reads it. You can open the same file in Wireshark on your computer.
- Other useful filters are `tcp port 80`, `src host 10.244.1.5`, `icmp` and `not port 22`. Join them with `and`, `or` and `not`.
- To capture inside one Pod with no `tcpdump`, use `kubectl debug <pod> -it --image=nicolaka/netshoot --target=<container>`. The containers of a Pod share the network.
- On `lab-w1`, `sudo crictl pods --namespace apps` also shows the Pods, without `kubectl`.

## Read more

- [Debug Running Pods](https://kubernetes.io/docs/tasks/debug/debug-application/debug-running-pod/)
- [Using Source IP](https://kubernetes.io/docs/tutorials/services/source-ip/)
