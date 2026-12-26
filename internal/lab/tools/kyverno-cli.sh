#!/bin/bash
# The program kyverno, which tests policies without a cluster.
set -euo pipefail
version=v1.20.0
case $(dpkg --print-architecture) in
  amd64) name=x86_64 sum=06b8f3ca7b5626473be8fb4d343ad54ab84e317142766f72420e7d44b80942e2 ;;
  arm64) name=arm64 sum=7d002205369f8ebb8a5570efb6a1bfc4fa02e67ca74d6d8cf2f27783e0e54759 ;;
esac
tmp=$(mktemp -d)
curl -fsSL -o "$tmp/kyverno.tgz" "https://github.com/kyverno/kyverno/releases/download/$version/kyverno-cli_${version}_linux_$name.tar.gz"
echo "$sum  $tmp/kyverno.tgz" | sha256sum -c -
tar xzf "$tmp/kyverno.tgz" -C /usr/local/bin kyverno
rm -r "$tmp"
