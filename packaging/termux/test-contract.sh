#!/usr/bin/env bash
# Non-privileged local contract tests. NOT Android / real runit acceptance.
set -euo pipefail
cd "$(dirname "$0")/../.."
for file in preinst postinst prerm postrm service/log/run; do sh -n "packaging/termux/$file"; done
for file in install.sh packaging/android/*.sh packaging/termux/{build.sh,service/run}; do bash -n "$file"; done
root=$(mktemp -d)
trap 'rm -rf -- "$root"' EXIT
p="$root/usr"
mkdir -p "$p"/{bin,tmp,etc/tls,share/iptv-cleaner,libexec/iptv-cleaner/service}
cp packaging/termux/config.default.json "$p/share/iptv-cleaner/"
touch "$p/etc/tls/cert.pem"
for f in preinst postinst prerm postrm service/run; do
  sed -e "s,/data/data/com.termux/files/usr,$p,g" -e 's|:/system/bin|:/usr/bin:/bin|g' "packaging/termux/$f" > "$root/${f##*/}"
done
cat > "$p/bin/id" <<'EOF'
#!/bin/sh
echo 10111
EOF
cat > "$p/bin/sv" <<'EOF'
#!/bin/sh
case "$1" in
 status) echo "${STATE:-down: fixture: 10s}" ;;
 *) echo "$*" >> "$PREFIX/calls" ;;
esac
EOF
cat > "$p/bin/iptv-cleaner" <<'EOF'
#!/bin/sh
set -eu
[ "$1" = serve ] && [ "$2" = "$PREFIX/etc/iptv-cleaner/config.json" ] || exit 1
[ "$TMPDIR" = "$SQLITE_TMPDIR" ] && [ "$IPTV_TOKEN" = 'test-do-not-evaluate-$(exit 1)' ]
EOF
chmod +x "$p"/bin/*
export PREFIX="$p" TMPDIR="$p/tmp"
sh "$root/postinst" configure
etc="$p/etc/iptv-cleaner"; svc="$p/var/service/iptv-cleaner"
[[ -L "$svc" && -e "$svc/down" && ! -e "$p/calls" ]]
[[ $(stat -c %a "$etc/environment") == 600 && $(stat -c %a "$etc/config.json") == 600 ]]
grep -Eq '^IPTV_TOKEN=[a-f0-9]{64}$' "$etc/environment"
printf 'IPTV_TOKEN=test-do-not-evaluate-$(exit 1)\n' > "$etc/environment"
printf '{"sources":["https://fixture.invalid/test"]}\n' > "$etc/config.json"
db="$p/var/lib/iptv-cleaner/quality-history.sqlite3"
sqlite3 "$db" 'create table fixture(i);insert into fixture values (42)'
sha256sum "$etc/config.json" "$etc/environment" "$db" > "$root/hashes"
bash "$root/run"
if TMPDIR="$p/tmp/../tmp" bash "$root/run"; then exit 1; fi
if STATE='warning: fixture: unable to open supervise/ok: Permission denied' sh "$root/prerm" upgrade; then exit 1; fi
mkdir -p "$svc/supervise"
mkfifo "$svc/supervise/ok"
STATE='run: fixture: 15s' sh "$root/prerm" upgrade
sh "$root/postinst" configure 0.0.0
[[ -e "$svc/down" ]]
grep -Fq -- '-w 15 start' "$p/calls"
rm -- "$svc/down"
sh "$root/prerm" upgrade
sh "$root/postinst" configure 0.0.0
[[ ! -e "$svc/down" ]]
sha256sum -c "$root/hashes"
STATE='run: fixture: 15s' sh "$root/prerm" remove
sh "$root/postinst" abort-remove
[[ -L "$svc" && ! -e "$svc/down" && ! -e "$svc/.restart-after-upgrade" ]]
[[ $(grep -cF -- '-w 15 start' "$p/calls") == 2 ]]
sh "$root/prerm" remove
sh "$root/postrm" remove
[[ ! -L "$svc" ]]
sha256sum -c "$root/hashes"
[[ "$(sqlite3 "$db" 'select i from fixture')" == 42 ]]
if TERMUX_VERSION=fixture bash install.sh latest; then exit 1; fi
if bash install.sh invalid-tag; then exit 1; fi
# Exercise both Termux installer paths with local downloads and a
# fake dpkg/apt frontend. In particular, x86_64 is a single architecture.
mkdir -p "$root/system/bin"
sed -e "s,/data/data/com.termux/files/usr,$p,g" -e "s,/system/bin,$root/system/bin,g" -e "s|:$root/system/bin|:$root/system/bin:/usr/bin:/bin|g" install.sh > "$root/install.sh"
ln -s "$(command -v bash)" "$p/bin/bash"
ln -s /bin/true "$root/system/bin/linker64"
printf '#!/bin/sh\necho 28\n' > "$root/system/bin/getprop"
cat > "$p/bin/uname" <<'EOF'
#!/bin/sh
if [ "$1" = -m ]; then echo "$ABI"; else echo Linux; fi
EOF
cat > "$p/bin/dpkg" <<'EOF'
#!/bin/sh
echo "${DPKG_ARCH:-$ABI}"
EOF
cat > "$p/bin/dpkg-deb" <<'EOF'
#!/bin/sh
case "$3" in
  Architecture) echo "${BAD_ABI:-$ABI}" ;;
  Package) echo "${PACKAGE_NAME:-iptv-cleaner-termux}" ;;
  Version) echo "${PACKAGE_VERSION:-1.2.3}" ;;
  *) exit 1 ;;
esac
EOF
cat > "$p/bin/apt-get" <<'EOF'
#!/bin/sh
set -eu
if [ "$MODE" = termux ]; then
  [ "$1" = --no-remove ]
  shift
fi
confirm=interactive
if [ "$1" = --assume-yes ]; then confirm=yes; shift; fi
[ "$1" = install ] && [ "${2##*/}" = "$ASSET" ] && [ -s "$2" ] && [ "$#" = 2 ]
printf '%s:%s\n' "$ABI" "$confirm" >> "$INSTALL_LOG"
EOF
cat > "$p/bin/sudo" <<'EOF'
#!/bin/sh
exec "$@"
EOF
cat > "$p/bin/curl" <<'EOF'
#!/bin/bash
set -eu
echo "$*" >> "$DOWNLOAD_LOG"
case "${!#}" in
 */releases/latest)
   [[ ${FIXTURE:-} != no-stable ]] || exit 22
   printf 'https://github.com/billradar/IPTV-Cleaner/releases/tag/v1.2.3' ;;
 */checksums.sha256)
   [[ ${FIXTURE:-} != no-manifest ]] || exit 22
   [[ "$*" == *"/download/$TAG/checksums.sha256"* ]]
   checksum=$(printf fixture | sha256sum | cut -d' ' -f1)
   case "${FIXTURE:-}" in
     no-asset) printf '%s  iptv-cleaner_1.2.3_amd64.deb\n' "$checksum" ;;
     wrong-tag) printf '%s  iptv-cleaner-termux_9.9.9_%s.deb\n' "$checksum" "$ABI" ;;
     duplicate) printf '%s  %s\n' "$checksum" "$ASSET" "$checksum" "$ASSET" ;;
     *) printf '%s  %s\n' "$checksum" "$ASSET" ;;
   esac > "${!#}" ;;
 */"$ASSET")
   [[ "$*" == *"/download/$TAG/$ASSET"* ]]
   if [[ ${FIXTURE:-} == corrupt ]]; then printf corrupt > "${!#}"; else printf fixture > "${!#}"; fi ;;
 *) exit 1 ;;
esac
EOF
chmod +x "$p"/bin/{uname,dpkg,dpkg-deb,apt-get,curl,sudo} "$root/system/bin/getprop"
export PATH="$p/bin:$PATH" MODE=termux TERMUX_VERSION=test TAG=v1.2.3
export INSTALL_LOG="$root/installed" DOWNLOAD_LOG="$root/downloads"
for abi in aarch64 x86_64; do
  export ABI="$abi" ASSET="iptv-cleaner-termux_1.2.3_$abi.deb"
  bash "$root/install.sh" v1.2.3
  bash "$root/install.sh" --yes v1.2.3
  TAG=nightly-42 bash "$root/install.sh" nightly-42 --yes
  bash "$root/install.sh" --yes
done
expected=$'aarch64:interactive\naarch64:yes\naarch64:yes\naarch64:yes\nx86_64:interactive\nx86_64:yes\nx86_64:yes\nx86_64:yes'
[[ $(cat "$INSTALL_LOG") == "$expected" ]]
bash "$root/install.sh" --help | grep -q 'Termux only'
fail() {
  message=$1; shift
  if "$@" > "$root/error" 2>&1; then
    echo 'Unexpected installer success' >&2
    return 1
  fi
  grep -Fq -- "$message" "$root/error"
  [[ $(cat "$INSTALL_LOG") == "$expected" ]]
}
: > "$DOWNLOAD_LOG"
fail 'Usage:' bash "$root/install.sh" --yes --yes
fail 'Usage:' bash "$root/install.sh" --unknown
fail 'Usage:' bash "$root/install.sh" latest v1.2.3
fail 'Invalid release tag' bash "$root/install.sh" nightly-latest
[[ ! -s "$DOWNLOAD_LOG" ]]
fail 'Could not resolve a public stable release' env FIXTURE=no-stable bash "$root/install.sh" --yes
fail 'Could not download checksums.sha256' env FIXTURE=no-manifest bash "$root/install.sh" --yes v1.2.3
fail 'has no verified Termux package for x86_64' env FIXTURE=no-asset bash "$root/install.sh" --yes v1.2.3
fail 'Missing or ambiguous package' env FIXTURE=duplicate bash "$root/install.sh" --yes v1.2.3
fail 'Package version mismatch' env FIXTURE=wrong-tag bash "$root/install.sh" --yes v1.2.3
fail 'FAILED' env FIXTURE=corrupt bash "$root/install.sh" --yes v1.2.3
fail 'Termux package metadata mismatch' env BAD_ABI=amd64 bash "$root/install.sh" --yes v1.2.3
fail 'Termux package metadata mismatch' env PACKAGE_NAME=iptv-cleaner bash "$root/install.sh" --yes v1.2.3
fail 'Termux package metadata mismatch' env PACKAGE_VERSION=2.3.4 bash "$root/install.sh" --yes v1.2.3
# Linux uses the original script and still grants only an interactive apt install.
: > "$DOWNLOAD_LOG"
fail '--yes is supported only in Termux' env TERMUX_VERSION= ABI=x86_64 DPKG_ARCH=amd64 bash install.sh --yes
[[ ! -s "$DOWNLOAD_LOG" ]]
env TERMUX_VERSION= ABI=x86_64 DPKG_ARCH=amd64 BAD_ABI=amd64 PACKAGE_NAME=iptv-cleaner MODE=linux ASSET=iptv-cleaner_1.2.3_amd64.deb bash install.sh v1.2.3
[[ $(cat "$INSTALL_LOG") == "$expected"$'\nx86_64:interactive' ]]
echo "Termux script contracts passed (host mocks only)"
