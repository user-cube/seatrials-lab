#!/bin/bash
# The program trivy, which looks for vulnerabilities in images.
set -euo pipefail
version=0.77.0
case $(dpkg --print-architecture) in
  amd64) name=64bit sum=c9504e6ff8184b91e8e7266c84ad8538f76347f1e5488e07cb083855883cd9a6 ;;
  arm64) name=ARM64 sum=fd74c0251b136a68532f1cdbe38c3a52c2da1b4f11b0b81f643babfbc36ca595 ;;
esac
tmp=$(mktemp -d)
curl -fsSL -o "$tmp/trivy.tgz" "https://github.com/aquasecurity/trivy/releases/download/v$version/trivy_${version}_Linux-$name.tar.gz"
echo "$sum  $tmp/trivy.tgz" | sha256sum -c -
tar xzf "$tmp/trivy.tgz" -C /usr/local/bin trivy
rm -r "$tmp"
