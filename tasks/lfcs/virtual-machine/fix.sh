#!/bin/bash
set -euo pipefail
virsh destroy billing
virsh setvcpus billing 2 --maximum --config
virsh setvcpus billing 2 --config
virsh setmaxmem billing 256M --config
virsh setmem billing 256M --config
virsh vol-create-as default billing-data 1G --format qcow2
virsh attach-disk billing "$(virsh vol-path billing-data --pool default)" vdb --subdriver qcow2 --config
virsh autostart billing
virsh start billing
virsh undefine old-billing --remove-all-storage --nvram 2>/dev/null || virsh undefine old-billing --remove-all-storage
