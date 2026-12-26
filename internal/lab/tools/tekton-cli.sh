#!/bin/bash
# The program tkn.
set -euo pipefail
version=0.47.1
arch=$(uname -m)
case $arch in
  x86_64) sum=0c6eba5fd195831b302a266070fcd819e1bf6ffdbdad2ea58e8ac7624ade5cfc ;;
  aarch64) sum=6a68cb28fac546756754d92ebef881e72640256ae3cc6cbcf29d17050e48f046 ;;
esac
tmp=$(mktemp -d)
curl -fsSL -o "$tmp/tkn.tgz" "https://github.com/tektoncd/cli/releases/download/v$version/tkn_${version}_Linux_$arch.tar.gz"
echo "$sum  $tmp/tkn.tgz" | sha256sum -c -
tar xzf "$tmp/tkn.tgz" -C /usr/local/bin tkn
rm -r "$tmp"
