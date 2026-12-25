# Gives a cloned VM its own name, address and identity. The nodes of the open
# lab are clones of the same VM.
hostnamectl set-hostname "$NODE"
sed -i -E "s#10\.110\.0\.[0-9]+/24#$NODE_IP/24#" /etc/netplan/90-seatrials.yaml
netplan apply 2> /dev/null
rm -f /etc/machine-id
systemd-machine-id-setup 2> /dev/null
# The logs are in a folder with the name of the old identity.
rm -rf /var/log/journal/*
systemctl restart systemd-journald
sed -i '/^10\.110\.0\./d' /etc/hosts
printf '%b' "$HOSTS" >> /etc/hosts
# Each VM also has an address from DHCP. The cluster uses the fixed one.
if [ -f /etc/kubernetes/ready ]; then echo "KUBELET_EXTRA_ARGS=--node-ip=$NODE_IP" > /etc/default/kubelet; fi
