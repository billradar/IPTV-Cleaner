#!/data/data/com.termux/files/usr/bin/bash
# Read-only: run over SSH before any staging and again on the device.
set -euo pipefail
[[ ${PREFIX:-} == /data/data/com.termux/files/usr && $(id -u) != 0 ]]
[[ $HOME == /data/data/com.termux/files/home ]]
[[ -f "$HOME/.iptv-disposable-lab" && ! -L "$HOME/.iptv-disposable-lab" ]]
[[ $(<"$HOME/.iptv-disposable-lab") == 'IPTV-Cleaner test only' ]]
api=$(/system/bin/getprop ro.build.version.sdk)
[[ "$api" =~ ^[1-9][0-9]{1,2}$ && "$api" -ge 28 && $(/system/bin/getenforce) == Enforcing ]]
[[ $1 == aarch64 || $1 == x86_64 ]]
[[ $(dpkg --print-architecture) == "$1" && $(uname -m) == "$1" ]]
[[ ${TERMUX_APK_RELEASE:-} == F_DROID || ${TERMUX_APK_RELEASE:-} == GITHUB ]]
[[ -x "$PREFIX/bin/sv" && -s "$PREFIX/etc/tls/cert.pem" ]]
for path in bin/iptv-cleaner etc/iptv-cleaner var/lib/iptv-cleaner var/log/iptv-cleaner var/service/iptv-cleaner libexec/iptv-cleaner share/iptv-cleaner; do
  [[ ! -e "$PREFIX/$path" && ! -L "$PREFIX/$path" ]]
done
for bin in jq dpkg-query curl ffmpeg ffprobe sqlite3; do command -v "$bin" >/dev/null; done
packages=$(dpkg-query -W -f='${Package}\n')
if grep -Eq '^iptv-cleaner(-termux)?$' <<<"$packages"; then exit 1; fi
# Only a maintainer-controlled test hostname, no arbitrary URL, IP or credentials.
[[ -f "$HOME/.iptv-fixture-host" && ! -L "$HOME/.iptv-fixture-host" ]]
host=$(<"$HOME/.iptv-fixture-host")
[[ "$host" =~ ^([a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?\.)+[a-z]{2,63}$ && ${#host} -le 253 ]]
