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
# Exercise both exact-tag Termux installer paths with local downloads and a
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
echo "$ABI"
EOF
cat > "$p/bin/dpkg-deb" <<'EOF'
#!/bin/sh
case "$3" in
  Architecture) echo "${BAD_ABI:-$ABI}" ;;
  Package) echo iptv-cleaner-termux ;;
  Version) echo 1.2.3 ;;
  *) exit 1 ;;
esac
EOF
cat > "$p/bin/apt-get" <<'EOF'
#!/bin/sh
set -eu
[ "$1" = install ] && [ "${2##*/}" = "iptv-cleaner-termux_1.2.3_$ABI.deb" ] && [ -s "$2" ] || exit 1
echo "$ABI" >> "$PREFIX/installed"
EOF
cat > "$p/bin/curl" <<'EOF'
#!/bin/bash
set -eu
asset="iptv-cleaner-termux_1.2.3_$ABI.deb"
case "${!#}" in
  */checksums.sha256) printf '%s  %s\n' "$(printf fixture | sha256sum | cut -d' ' -f1)" "$asset" > "${!#}" ;;
  */"$asset") printf fixture > "${!#}" ;;
  *) exit 1 ;;
esac
EOF
chmod +x "$p"/bin/{uname,dpkg,dpkg-deb,apt-get,curl} "$root/system/bin/getprop"
for abi in aarch64 x86_64; do
  ABI="$abi" TERMUX_VERSION=test PATH="$p/bin:$PATH" bash "$root/install.sh" v1.2.3
  if BAD_ABI=amd64 ABI="$abi" TERMUX_VERSION=test PATH="$p/bin:$PATH" bash "$root/install.sh" v1.2.3; then exit 1; fi
done
[[ $(cat "$p/installed") == $'aarch64\nx86_64' ]]
echo "Termux script contracts passed (host mocks only)"
