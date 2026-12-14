#!/usr/bin/env bash
set -euo pipefail
arch=${1:?arch}; old=${2:?old version}; new=${3:?new version}
old_dir=$(realpath "${4:?old package directory}")
new_dir=$(realpath "${5:?new package directory}")
case "$arch" in amd64) rpmarch=x86_64;; arm64) rpmarch=aarch64;; *) exit 2;; esac
test -f "$old_dir/iptv-cleaner_${old}_${arch}.deb"
test -f "$new_dir/iptv-cleaner_${new}_${arch}.deb"
test -f "$old_dir/iptv-cleaner-${old}-1.${rpmarch}.rpm"
test -f "$new_dir/iptv-cleaner-${new}-1.${rpmarch}.rpm"
# Containers run natively on their architecture's hosted runner; no privileged container.
docker run --rm -v "$old_dir:/old:ro" -v "$new_dir:/new:ro" \
 -e OLD="$old" -e NEW="$new" -e ARCH="$arch" debian:13 bash -euxc '
 export DEBIAN_FRONTEND=noninteractive
 apt-get update
 apt-get install -y "/old/iptv-cleaner_${OLD}_${ARCH}.deb"
 test "$(dpkg-query -W -f="\${Version}" iptv-cleaner)" = "$OLD-1"
 test "$(stat -c %a /etc/iptv-cleaner/config.json)" = 600
 test "$(stat -c %a /etc/iptv-cleaner/environment)" = 600
 grep -Eq "^IPTV_TOKEN=[0-9a-f]{64}$" /etc/iptv-cleaner/environment
 printf "\n" >> /etc/iptv-cleaner/config.json
 cp /etc/iptv-cleaner/config.json /tmp/config.saved
 cp /etc/iptv-cleaner/environment /tmp/token.saved
 mkdir -p /var/lib/iptv-cleaner
 sqlite3 /var/lib/iptv-cleaner/fixture.sqlite3 "CREATE TABLE test (v INT); INSERT INTO test VALUES(42);"
 apt-get install -y "/new/iptv-cleaner_${NEW}_${ARCH}.deb"
 test "$(dpkg-query -W -f="\${Version}" iptv-cleaner)" = "$NEW-1"
 cmp /tmp/config.saved /etc/iptv-cleaner/config.json
 cmp /tmp/token.saved /etc/iptv-cleaner/environment
 test "$(sqlite3 /var/lib/iptv-cleaner/fixture.sqlite3 "SELECT v FROM test;")" = 42
 printf "#EXTM3U\n#EXTINF:-1,Test\nhttps://example.test/live\n" >/tmp/in.m3u
 iptv-cleaner /tmp/in.m3u >/tmp/out.m3u
 cmp /tmp/in.m3u /tmp/out.m3u
 apt-get purge -y iptv-cleaner
 test ! -e /usr/bin/iptv-cleaner
 cmp /tmp/config.saved /etc/iptv-cleaner/config.json
 cmp /tmp/token.saved /etc/iptv-cleaner/environment
 test "$(sqlite3 /var/lib/iptv-cleaner/fixture.sqlite3 "SELECT v FROM test;")" = 42
 '
docker run --rm -v "$old_dir:/old:ro" -v "$new_dir:/new:ro" \
 -e OLD="$old" -e NEW="$new" -e ARCH="$rpmarch" fedora:44 bash -euxc '
 dnf -y install "/old/iptv-cleaner-${OLD}-1.${ARCH}.rpm"
 test "$(rpm -q --qf "%{VERSION}-%{RELEASE}" iptv-cleaner)" = "$OLD-1"
 test "$(stat -c %a /etc/iptv-cleaner/config.json)" = 600
 test "$(stat -c %a /etc/iptv-cleaner/environment)" = 600
 grep -Eq "^IPTV_TOKEN=[0-9a-f]{64}$" /etc/iptv-cleaner/environment
 printf "\n" >> /etc/iptv-cleaner/config.json
 cp /etc/iptv-cleaner/config.json /tmp/config.saved
 cp /etc/iptv-cleaner/environment /tmp/token.saved
 mkdir -p /var/lib/iptv-cleaner
 sqlite3 /var/lib/iptv-cleaner/fixture.sqlite3 "CREATE TABLE test (v INT); INSERT INTO test VALUES(42);"
 dnf -y upgrade "/new/iptv-cleaner-${NEW}-1.${ARCH}.rpm"
 test "$(rpm -q --qf "%{VERSION}-%{RELEASE}" iptv-cleaner)" = "$NEW-1"
 cmp /tmp/config.saved /etc/iptv-cleaner/config.json
 cmp /tmp/token.saved /etc/iptv-cleaner/environment
 test "$(sqlite3 /var/lib/iptv-cleaner/fixture.sqlite3 "SELECT v FROM test;")" = 42
 printf "#EXTM3U\n#EXTINF:-1,Test\nhttps://example.test/live\n" >/tmp/in.m3u
 iptv-cleaner /tmp/in.m3u >/tmp/out.m3u
 cmp /tmp/in.m3u /tmp/out.m3u
 dnf -y remove iptv-cleaner
 test ! -e /usr/bin/iptv-cleaner
 cmp /tmp/config.saved /etc/iptv-cleaner/config.json
 cmp /tmp/token.saved /etc/iptv-cleaner/environment
 test -s /var/lib/iptv-cleaner/fixture.sqlite3
 '
