#!/usr/bin/env bash
# Hosted x86_64 AVD smoke only. Does not qualify a Termux package.
set -euo pipefail
dir="/data/local/tmp/iptv-${GITHUB_RUN_ID:?}-${GITHUB_RUN_ATTEMPT:?}"
adb shell 'test "$(id -u)" != 0 && test "$(getenforce)" = Enforcing'
adb shell "mkdir -m 700 '$dir'"
trap 'adb shell "rm -rf -- $dir"' EXIT
adb push dist/android-amd64/iptv-cleaner dist/android-amd64/runtime.test "$dir/"
adb shell "cd '$dir' && chmod 700 iptv-cleaner runtime.test && TMPDIR='$dir' sh -s" <<'EOF'
set -eu
printf '#EXTM3U\n#EXTINF:-1,Local\nhttps://fixture.invalid/live\n' > sample.m3u
./iptv-cleaner sample.m3u sample.m3u > merged.m3u
cmp sample.m3u merged.m3u
./runtime.test -test.run '^(TestMobile.*|TestPublicAddresses|TestAtomicAndAuth)$' -test.v -test.timeout 120s
EOF
