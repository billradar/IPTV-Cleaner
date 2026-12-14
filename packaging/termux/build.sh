#!/usr/bin/env bash
# nFPM's generic Linux mappings aren't Termux dpkg's ABI names. Build a
# separate package with literal Termux paths (not a relocatable Debian root).
set -euo pipefail
cd "$(dirname "$0")/../.."
arch=${1:?arm64 or amd64}
version=${2:?numeric version}
binary=${3:?verified Android binary}
out=${4:?destination}
case "$arch" in
  arm64) abi=aarch64 ;;
  amd64) abi=x86_64 ;;
  *) exit 2 ;;
esac
[[ "$version" =~ ^[0-9]+\.[0-9]+\.[0-9]+$ ]]
sha=$(git rev-parse HEAD)
[[ "$sha" == "${GITHUB_SHA:-$sha}" ]]
go run ./packaging/android/verify "$binary" "$arch" "$sha"
prefix=/data/data/com.termux/files/usr
tmp=$(mktemp -d)
trap 'rm -rf -- "$tmp"' EXIT
umask 022
root="$tmp/pkg"
install -Dm0700 "$binary" "$root$prefix/bin/iptv-cleaner"
install -Dm0600 packaging/termux/config.default.json "$root$prefix/share/iptv-cleaner/config.default.json"
for f in run log/run; do
  install -Dm0700 "packaging/termux/service/$f" "$root$prefix/libexec/iptv-cleaner/service/$f"
done
# Restrict package-owned subdirectories, never chmod shared parents.
chmod 0700 "$root$prefix/share/iptv-cleaner" "$root$prefix/libexec/iptv-cleaner"{,/service,/service/log}
for script in preinst postinst prerm postrm; do
  install -Dm0755 "packaging/termux/$script" "$root/DEBIAN/$script"
done
cat > "$root/DEBIAN/control" <<EOF
Package: iptv-cleaner-termux
Version: $version
Architecture: $abi
Maintainer: billradar <56966687+billradar@users.noreply.github.com>
Depends: ffmpeg, sqlite, ca-certificates, termux-services, coreutils, bash
Conflicts: iptv-cleaner
Section: net
Priority: optional
Homepage: https://github.com/billradar/IPTV-Cleaner
X-Source-Commit: $sha
Description: Native Bionic IPTV playlist cleaner for Termux (API 28+)
EOF
mkdir -p "$out"
package="$out/iptv-cleaner-termux_${version}_${abi}.deb"
dpkg-deb --root-owner-group -Zxz --build "$root" "$package"
python3 packaging/termux/check.py "$package" "$arch" "$version" "$binary" "$sha"
