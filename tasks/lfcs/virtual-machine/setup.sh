#!/bin/bash
if [ "$(dpkg --print-architecture)" = arm64 ]; then qemu=(qemu-system-arm qemu-efi-aarch64); else qemu=(qemu-system-x86 ovmf); fi
set -euo pipefail
export DEBIAN_FRONTEND=noninteractive
apt-get update -q
apt-get install -yq libvirt-daemon-system libvirt-clients virtinst qemu-utils "${qemu[@]}"

systemctl enable --now libvirtd
until virsh list >/dev/null 2>&1; do sleep 1; done
virsh pool-info default >/dev/null 2>&1 || virsh pool-define-as default dir --target /var/lib/libvirt/images
virsh pool-build default || true
virsh pool-start default 2>/dev/null || true
virsh pool-autostart default
for name in billing old-billing; do
  virsh vol-create-as default $name.qcow2 200M --format qcow2
  virt-install --name $name --memory 128 --vcpus 1 --disk vol=default/$name.qcow2,bus=virtio --import --osinfo generic --network none --graphics none --console pty,target.type=serial --noautoconsole --virt-type qemu
done
virsh destroy old-billing
# These machines have no system that answers, so the host does not wait for them when it stops.
mkdir -p /etc/systemd/system/libvirt-guests.service.d
printf '[Service]
ExecStop=
ExecStop=/bin/sh -c "for d in $(virsh list --name); do virsh destroy $$d; done"
' > /etc/systemd/system/libvirt-guests.service.d/lab.conf
printf 'ON_BOOT=ignore
' > /etc/default/libvirt-guests
mkdir -p /etc/systemd/logind.conf.d
printf '[Login]
InhibitDelayMaxSec=1
' > /etc/systemd/logind.conf.d/zz-lab.conf
systemctl restart systemd-logind
systemctl daemon-reload
