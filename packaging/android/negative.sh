#!/usr/bin/env bash
# Structural tests only; never generate a positive device receipt here.
set -euo pipefail
arch=$1
case "$arch" in
  arm64) abi=aarch64; other=amd64 ;;
  amd64) abi=x86_64; other=arm64 ;;
  *) exit 2 ;;
esac
dir="dist/android-$arch"
sha=$(git rev-parse HEAD)
deb="$dir/iptv-cleaner-termux_0.0.1_$abi.deb"
reject() {
  if "$@"; then echo 'Unexpected gate pass' >&2; exit 1; fi
}
reject go run ./packaging/android/verify "$dir/iptv-cleaner" "$other" "$sha"
reject go run ./packaging/android/verify "$dir/iptv-cleaner" "$arch" "$(printf '%064d' 0)"
reject go run ./packaging/android/verify /bin/true "$arch" "$sha"
reject python3 packaging/termux/check.py "$deb" "$other" 0.0.1 "$dir/iptv-cleaner" "$sha"
bad=$(mktemp -d "$dir/bad.XXXXXXXX")
trap 'rm -rf -- "$bad"' EXIT
mkdir -p "$bad/root"
dpkg-deb -R "$deb" "$bad/root"
printf 'not allowed\n' > "$bad/root/unexpected"
dpkg-deb --root-owner-group --build "$bad/root" "$bad/${deb##*/}"
reject python3 packaging/termux/check.py "$bad/${deb##*/}" "$arch" 0.0.1 "$dir/iptv-cleaner" "$sha"
rm -- "$bad/root/unexpected"
sed -i 's/^Architecture: .*/Architecture: amd64/' "$bad/root/DEBIAN/control"
dpkg-deb --root-owner-group --build "$bad/root" "$bad/${deb##*/}"
reject python3 packaging/termux/check.py "$bad/${deb##*/}" "$arch" 0.0.1 "$dir/iptv-cleaner" "$sha"
mkdir -p "$bad/evidence"
cp "$deb" "$bad/evidence/"
tar -C "$dir" -czf "$bad/evidence/iptv-cleaner-android-$arch.tar.gz" iptv-cleaner
export PKG_VERSION=0.0.1 GITHUB_SHA="$sha" GITHUB_RUN_ID=42 GITHUB_RUN_ATTEMPT=2
reject python3 packaging/android/qualify.py "$bad/evidence" "$bad"
echo "cross-only $abi $sha 42 1" > "$bad/evidence/$arch.receipt"
reject python3 packaging/android/qualify.py "$bad/evidence" "$bad"
