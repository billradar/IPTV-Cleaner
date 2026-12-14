#!/usr/bin/env bash
set -euo pipefail
umask 077
repo=https://github.com/billradar/IPTV-Cleaner
tag=${1:-latest}
[[ $# -le 1 ]] || { echo "Usage: bash install.sh [latest|vX.Y.Z|nightly-RUN_ID]" >&2; exit 2; }
[[ "$tag" == latest || "$tag" =~ ^v(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$ || "$tag" =~ ^nightly-[0-9]+$ ]] || { echo "Invalid release tag" >&2; exit 2; }
[[ "$(uname -s)" == Linux ]] || { echo "Linux only" >&2; exit 2; }
case "$(uname -m)" in
 x86_64) arch=amd64; rpmarch=x86_64;;
 aarch64|arm64) arch=arm64; rpmarch=aarch64;;
 *) echo "Only AMD64 and ARM64 are supported" >&2; exit 2;;
esac
for bin in curl sha256sum awk mktemp; do command -v "$bin" >/dev/null || { echo "Missing dependency: $bin" >&2; exit 1; }; done
if [[ -e /system/bin/linker64 || -e /system/bin/getprop || -n "${TERMUX_VERSION:-}" || "${PREFIX:-}" == /data/* ]]; then
 # Android must not fall through to a Linux package manager or sudo.
 p=/data/data/com.termux/files/usr
 [[ "${PREFIX:-}" == "$p" && -x /system/bin/linker64 && -x /system/bin/getprop &&
    "$(id -u)" != 0 && "$(/system/bin/getprop ro.build.version.sdk)" -ge 28 &&
    -x "$p/bin/bash" && -x "$p/bin/apt-get" && -x "$p/bin/dpkg-deb" &&
    "$("$p/bin/dpkg" --print-architecture)" == "$rpmarch" ]] ||
   { echo "Requires stock non-root Termux (API 28+, matching 64-bit ABI)" >&2; exit 1; }
 export PATH="$p/bin:/system/bin"
 export TMPDIR="${TMPDIR:-$p/tmp}"
 [[ "$TMPDIR" == "$p/tmp" && ! -L "$TMPDIR" && -d "$TMPDIR" && -w "$TMPDIR" ]] || exit 1
 format=termux
 pattern="^iptv-cleaner-termux_[0-9]+[.][0-9]+[.][0-9]+_${rpmarch}[.]deb$"
elif command -v dpkg >/dev/null && command -v apt-get >/dev/null; then
 [[ "$(dpkg --print-architecture)" == "$arch" ]] || { echo "Kernel/userspace architecture mismatch" >&2; exit 1; }
 format=deb
 pattern="^iptv-cleaner_[0-9]+\.[0-9]+\.[0-9]+_${arch}\.deb$"
elif command -v rpm >/dev/null && command -v dnf >/dev/null; then
 [[ "$(rpm --eval '%{_arch}')" == "$rpmarch" ]] || { echo "Kernel/userspace architecture mismatch" >&2; exit 1; }
 format=rpm
 pattern="^iptv-cleaner-[0-9]+\.[0-9]+\.[0-9]+-1\.${rpmarch}\.rpm$"
else
 echo "No supported package manager; use the release tar.gz and manual deployment instructions." >&2
 exit 1
fi
tmp=$(mktemp -d)
trap 'rm -rf -- "$tmp"' EXIT
trap 'exit 130' INT
trap 'exit 143' TERM
download(){
 curl --fail --silent --show-error --location --proto '=https' --proto-redir '=https' --connect-timeout 15 --max-time 600 --retry 2 "$1" -o "$2"
}
# Resolve latest once to a concrete stable tag, never mix files from two releases.
if [[ "$tag" == latest ]]; then
 url=$(curl --fail --silent --show-error --location --proto '=https' --proto-redir '=https' --connect-timeout 15 --max-time 60 -o /dev/null -w '%{url_effective}' "$repo/releases/latest")
 [[ "$url" =~ ^https://github\.com/billradar/IPTV-Cleaner/releases/tag/(v[0-9]+\.[0-9]+\.[0-9]+)$ ]] || { echo "No public stable release found; specify an exact nightly tag if desired." >&2; exit 1; }
 tag=${BASH_REMATCH[1]}
fi
base="$repo/releases/download/$tag"
download "$base/checksums.sha256" "$tmp/checksums.sha256"
# Allow exactly one expected package filename, and exactly one 64-digit checksum.
mapfile -t matches < <(awk -v pat="$pattern" 'NF==2 && $2 ~ pat && length($1)==64 && $1 ~ /^[0-9a-fA-F]+$/ {print $1 " " $2}' "$tmp/checksums.sha256")
[[ ${#matches[@]} == 1 ]] || { echo "Missing or ambiguous package in checksum manifest" >&2; exit 1; }
read -r digest asset <<< "${matches[0]}"
if [[ "$tag" == v* ]]; then
 version=${tag#v}
 if [[ "$format" == termux ]]; then expected="iptv-cleaner-termux_${version}_${rpmarch}.deb"
 elif [[ "$format" == deb ]]; then expected="iptv-cleaner_${version}_${arch}.deb"; else expected="iptv-cleaner-${version}-1.${rpmarch}.rpm"; fi
 [[ "$asset" == "$expected" ]] || { echo "Package version mismatch" >&2; exit 1; }
fi
download "$base/$asset" "$tmp/$asset"
(cd "$tmp"; printf '%s  %s\n' "$digest" "$asset" | sha256sum -c -)
if [[ "$format" == termux ]]; then
 version=${asset#iptv-cleaner-termux_}
 version=${version%"_${rpmarch}.deb"}
 [[ "$(dpkg-deb -f "$tmp/$asset" Package)" == iptv-cleaner-termux &&
    "$(dpkg-deb -f "$tmp/$asset" Architecture)" == "$rpmarch" &&
    "$(dpkg-deb -f "$tmp/$asset" Version)" == "$version" ]] ||
   { echo 'Termux package metadata mismatch' >&2; exit 1; }
 apt-get install "$tmp/$asset"
 echo "Installed. Edit $PREFIX/etc/iptv-cleaner/config.json before enabling iptv-cleaner."
 exit 0
elif [[ "$format" == deb ]]; then
 [[ "$(dpkg-deb -f "$tmp/$asset" Package)" == iptv-cleaner && "$(dpkg-deb -f "$tmp/$asset" Architecture)" == "$arch" ]]
else
 [[ "$(rpm -qp --qf '%{NAME} %{ARCH}' "$tmp/$asset")" == "iptv-cleaner $rpmarch" ]]
fi
echo "Verified $asset from $tag"
if [[ "$(id -u)" == 0 ]]; then elevate=(); else command -v sudo >/dev/null || { echo "sudo required" >&2; exit 1; }; elevate=(sudo); fi
# Keep the private download directory private; apt may use unsandboxed local read as root.
if [[ "$format" == deb ]]; then
 "${elevate[@]}" apt-get install "$tmp/$asset"
else
 "${elevate[@]}" dnf install "$tmp/$asset"
fi
echo "Installed. Edit /etc/iptv-cleaner/config.json, then: sudo systemctl enable --now iptv-cleaner"
