#!/data/data/com.termux/files/usr/bin/bash
# Only for a disposable, explicitly opted-in, preprovisioned Termux lab.
# No APK installs, system changes, privilege elevation, or third-party streams.
set -euo pipefail
umask 077
[[ ${PREFIX:-} == /data/data/com.termux/files/usr && $(id -u) != 0 ]]
[[ $(/system/bin/getenforce) == Enforcing && $(/system/bin/getprop ro.build.version.sdk) -ge 28 ]]
[[ $(dpkg --print-architecture) == "$1" && $(uname -m) == "$1" ]]
[[ -f "$HOME/.iptv-disposable-lab" && $(cat "$HOME/.iptv-disposable-lab") == 'IPTV-Cleaner test only' ]]
[[ -x "$PREFIX/bin/sv" && -s "$PREFIX/etc/tls/cert.pem" ]]
export SVDIR="$PREFIX/var/service" TMPDIR="$PREFIX/tmp" SSL_CERT_FILE="$PREFIX/etc/tls/cert.pem" CI=true
export SQLITE_TMPDIR="$TMPDIR"
# Never operate on an existing installation, stopped service or user state.
for path in bin/iptv-cleaner etc/iptv-cleaner var/lib/iptv-cleaner var/log/iptv-cleaner var/service/iptv-cleaner libexec/iptv-cleaner; do
  [[ ! -e "$PREFIX/$path" && ! -L "$PREFIX/$path" ]]
done
! dpkg-query -W iptv-cleaner-termux >/dev/null 2>&1 || exit 1
sha256sum -c hashes
./runtime.test -test.timeout 240s -test.v
cfg="$PREFIX/etc/iptv-cleaner"
db="$PREFIX/var/lib/iptv-cleaner/fixture.sqlite3"
svc="$SVDIR/iptv-cleaner"
dpkg -i old.deb
[[ -f "$svc/down" && $(stat -c %a "$cfg/config.json") == 600 && $(stat -c %a "$cfg/environment") == 600 ]]
grep -Eq '^IPTV_TOKEN=[0-9a-f]{64}$' "$cfg/environment"
# Service must remain down until explicitly requested.
for _ in {1..25}; do
  if sv status "$svc" 2>/dev/null | grep -q '^down:'; then break; fi
  sleep 1
done
sv status "$svc" | grep -q '^down:'
printf '{"sources":["https://media.invalid/list"],"data_dir":"%s/var/lib/iptv-cleaner"}\n' "$PREFIX" > "$cfg/.fixture"
mv "$cfg/.fixture" "$cfg/config.json"
sqlite3 "$db" 'CREATE TABLE fixture(value);INSERT INTO fixture VALUES(42)'
sha256sum "$cfg/config.json" "$cfg/environment" "$db" > state
dpkg -i current.deb
sha256sum -c state
[[ -f "$svc/down" ]]
cmp "$PREFIX/bin/iptv-cleaner" iptv-cleaner
printf '#EXTM3U\n#EXTINF:-1,Fixture\nhttps://media.invalid/live\n' > sample.m3u
iptv-cleaner sample.m3u sample.m3u > merged.m3u
cmp sample.m3u merged.m3u
status_ok() {
  for _ in {1..20}; do
    if curl -qfsS --noproxy '*' --max-time 2 http://127.0.0.1:8080/admin -o admin.html 2>/dev/null; then
      test -s admin.html
      [[ $(curl -qsS --noproxy '*' --max-time 2 -o /dev/null -w '%{http_code}' http://127.0.0.1:8080/api/status) == 401 ]]
      return 0
    fi
    sleep 1
  done
  return 1
}
sv -w 15 start "$svc"
status_ok
sv -w 15 restart "$svc"
status_ok
sv -w 15 stop "$svc"
if curl -qs --noproxy '*' --max-time 2 http://127.0.0.1:8080/admin -o /dev/null; then exit 1; fi
sv-enable iptv-cleaner
[[ ! -e "$svc/down" ]]
status_ok
sv-disable iptv-cleaner
sv -w 15 stop "$svc"
[[ -e "$svc/down" ]]
dpkg -r iptv-cleaner-termux
[[ ! -e "$PREFIX/bin/iptv-cleaner" && ! -L "$svc" ]]
sha256sum -c state
[[ $(sqlite3 "$db" 'SELECT value FROM fixture') == 42 ]]
# Leave these intentionally retained fixture files on the disposable device.
printf 'termux-verified %s %s %s %s\n' "$1" "$2" "$3" "$4" > receipt
