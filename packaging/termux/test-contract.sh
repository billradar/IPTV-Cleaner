#!/usr/bin/env bash
# Non-privileged local contract tests. NOT Android / real runit acceptance.
set -euo pipefail
cd "$(dirname "$0")/../.."
for file in preinst postinst prerm service/log/run; do sh -n "packaging/termux/$file"; done
for file in install.sh packaging/termux/{build.sh,service/run}; do bash -n "$file"; done
root=$(mktemp -d)
trap 'rm -rf -- "$root"' EXIT
p="$root/usr"
mkdir -p "$p"/{bin,tmp,etc/tls,share/iptv-cleaner,libexec/iptv-cleaner/service}
cp packaging/termux/config.default.json "$p/share/iptv-cleaner/"
touch "$p/etc/tls/cert.pem"
for f in preinst postinst prerm service/run; do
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
sh "$root/prerm" remove
[[ ! -L "$svc" ]]
sha256sum -c "$root/hashes"
[[ "$(sqlite3 "$db" 'select i from fixture')" == 42 ]]
if TERMUX_VERSION=fixture bash install.sh latest; then exit 1; fi
if bash install.sh invalid-tag; then exit 1; fi
echo "Termux script contracts passed (host mocks only)"
