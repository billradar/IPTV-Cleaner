#!/data/data/com.termux/files/usr/bin/bash
# Only for a disposable, explicitly opted-in, preprovisioned Termux lab.
set -euo pipefail
umask 077
sha256sum -c hashes
. ./preflight.sh
export SVDIR="$PREFIX/var/service" TMPDIR="$PREFIX/tmp" SSL_CERT_FILE="$PREFIX/etc/tls/cert.pem" CI=true
export SQLITE_TMPDIR="$TMPDIR"
./runtime.test -test.timeout 240s -test.v
cfg="$PREFIX/etc/iptv-cleaner"
db="$PREFIX/var/lib/iptv-cleaner/quality-history.sqlite3"
svc="$SVDIR/iptv-cleaner"
base=http://127.0.0.1:8080
stopped() {
  if curl -qs --noproxy '*' --max-time 2 "$base/admin" -o /dev/null; then exit 1; fi
}
# Supply credentials on stdin, never via argv, shell traces or logs.
authorized() {
  local key
  read -r key < "$cfg/environment"
  [[ "$key" =~ ^IPTV_TOKEN=[0-9a-f]{64}$ ]] || return 1
  printf 'Authorization: Bearer %s\n' "${key#IPTV_TOKEN=}" |
    curl -qfsS -H @- --noproxy '*' --max-time 2 "$base/$1" -o "$2"
}
healthy() {
  for _ in {1..90}; do
    if curl -qfsS --noproxy '*' --max-time 2 "$base/admin" -o admin.html 2>/dev/null; then
      test -s admin.html
      [[ $(curl -qsS --noproxy '*' --max-time 2 -o /dev/null -w '%{http_code}' "$base/api/status") == 401 ]]
      authorized api/status status.json
      if jq -e '.Running==false and .Result=="success" and .Sources==1 and .Channels==1 and .Workers==2 and .IntervalSeconds==7200' status.json >/dev/null; then
        authorized best.m3u verified.m3u
        grep -Fxq "https://$host/iptv-test/sample.ts" verified.m3u
        [[ $(sqlite3 "$db" 'SELECT count(*) FROM history WHERE success>0') == 1 ]]
        return 0
      fi
    fi
    sleep 1
  done
  echo 'Controlled DNS/HTTPS synthetic media refresh did not pass' >&2
  exit 1
}
stopped
dpkg -i old.deb
[[ -f "$svc/down" && $(stat -c %a "$cfg/config.json") == 600 && $(stat -c %a "$cfg/environment") == 600 ]]
grep -Eq '^IPTV_TOKEN=[0-9a-f]{64}$' "$cfg/environment"
for _ in {1..25}; do
  if sv status "$svc" 2>/dev/null | grep -q '^down:'; then break; fi
  sleep 1
done
sv status "$svc" | grep -q '^down:'
stopped
# This must succeed through production DNS, public-IP policy and normal CA
# verification, not a mocked client, direct IP, custom trust store or live feed.
printf '{"sources":["https://%s/iptv-test/fixture.m3u"],"data_dir":"%s/var/lib/iptv-cleaner"}\n' "$host" "$PREFIX" > "$cfg/.fixture"
mv "$cfg/.fixture" "$cfg/config.json"
sha256sum "$cfg/config.json" "$cfg/environment" > state
sv -w 15 start "$svc"
healthy
sqlite3 "$db" 'CREATE TABLE fixture(value);INSERT INTO fixture VALUES(42)'
prior=$(sqlite3 "$db" 'SELECT samples FROM history')
[[ $prior -gt 0 && -e "$svc/down" ]]
dpkg -i current.deb
sha256sum -c state
[[ -f "$svc/down" ]]
cmp "$PREFIX/bin/iptv-cleaner" iptv-cleaner
healthy
[[ $(sqlite3 "$db" 'SELECT samples FROM history') -gt $prior ]]
[[ $(sqlite3 "$db" 'SELECT value FROM fixture') == 42 ]]
printf '#EXTM3U\n#EXTINF:-1,Fixture\nhttps://media.invalid/live\n' > sample.m3u
iptv-cleaner sample.m3u sample.m3u > merged.m3u
cmp sample.m3u merged.m3u
sv -w 15 restart "$svc"
healthy
sv -w 15 stop "$svc"
stopped
# A disabled reinstall must not become an opt-in.
dpkg -i current.deb
[[ -f "$svc/down" ]]
sv status "$svc" | grep -q '^down:'
stopped
sv-enable iptv-cleaner
[[ ! -e "$svc/down" ]]
healthy
sv-disable iptv-cleaner
sv -w 15 stop "$svc"
[[ -e "$svc/down" ]]
stopped
sv-enable iptv-cleaner
healthy
sha256sum "$db" >> state
dpkg -r iptv-cleaner-termux
stopped
[[ ! -e "$PREFIX/bin/iptv-cleaner" && ! -L "$svc" ]]
sha256sum -c state
[[ $(sqlite3 "$db" 'SELECT value FROM fixture') == 42 ]]
sha256sum -c hashes
# No token, fixture host or device identifier in retained evidence.
{
  printf 'termux-v2 %s %s %s %s\n' "$1" "$2" "$3" "$4"
  printf 'device %s %s enforcing nonroot\n' "$api" "$TERMUX_APK_RELEASE"
  echo 'passed cli admin auth dns https-ca ipv4 ipv6 ssrf ffmpeg ffprobe sqlite runit active-upgrade disabled-reinstall active-remove retention'
  sha256sum iptv-cleaner current.deb
} > receipt
