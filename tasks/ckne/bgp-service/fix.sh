#!/bin/bash
set -euo pipefail
kubectl apply -f - <<'EOF'
apiVersion: cilium.io/v2
kind: CiliumBGPAdvertisement
metadata:
  name: public
  labels:
    advertise: public
spec:
  advertisements:
    - advertisementType: Service
      service:
        addresses: [LoadBalancerIP]
      selector:
        matchLabels:
          announce: "yes"
---
apiVersion: cilium.io/v2
kind: CiliumBGPPeerConfig
metadata:
  name: router
spec:
  families:
    - afi: ipv4
      safi: unicast
      advertisements:
        matchLabels:
          advertise: public
---
apiVersion: cilium.io/v2
kind: CiliumBGPClusterConfig
metadata:
  name: lab
spec:
  nodeSelector:
    matchLabels:
      kubernetes.io/hostname: lab-w1
  bgpInstances:
    - name: lab
      localASN: 65010
      peers:
        - name: router
          peerASN: 65000
          peerAddress: 10.110.0.11
          peerConfigRef:
            name: router
EOF
