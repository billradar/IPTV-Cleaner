#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
arch=${1:?amd64 or arm64}
version=${2:?numeric package version}
binary=${3:?compiled native binary}
out=${4:?output directory}
case "$arch" in amd64) rpmarch=x86_64;; arm64) rpmarch=aarch64;; *) exit 2;; esac
[[ "$version" =~ ^[0-9]+\.[0-9]+\.[0-9]+$ ]]
test -x "$binary"
mkdir -p "$out"
export PKG_ARCH="$arch" PKG_VERSION="$version" PKG_BINARY="$binary"
nfpm package --config packaging/nfpm.yaml --packager deb --target "$out/iptv-cleaner_${version}_${arch}.deb"
nfpm package --config packaging/nfpm.yaml --packager rpm --target "$out/iptv-cleaner-${version}-1.${rpmarch}.rpm"
