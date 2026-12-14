#!/usr/bin/env bash
# The maintainer provisions isolated, ephemeral devices and trusted host keys.
# No developer machine or user installation is selected automatically.
set -euo pipefail
arch=$1
version=$2
case "$arch" in
  arm64) abi=aarch64 ;;
  amd64) abi=x86_64 ;;
  *) exit 2 ;;
esac
[[ "$GITHUB_REF" == refs/heads/main && "$GITHUB_SHA" == "$(git rev-parse HEAD)" ]]
[[ "$GITHUB_RUN_ID" =~ ^[0-9]+$ && "$GITHUB_RUN_ATTEMPT" =~ ^[0-9]+$ ]]
dir=dist/android-$arch
mkdir -p "$dir/old" "$dir/release"
bash packaging/termux/build.sh "$arch" 0.0.0 "$dir/iptv-cleaner" "$dir/old"
bash packaging/termux/build.sh "$arch" "$version" "$dir/iptv-cleaner" "$dir/release"
asset="iptv-cleaner-termux_${version}_$abi.deb"
chmod 0755 "$dir/iptv-cleaner"
tar -C "$dir" -czf "$dir/release/iptv-cleaner-android-$arch.tar.gz" iptv-cleaner
cp packaging/android/{device,preflight}.sh "$dir/"
cd "$dir"
ln "old/iptv-cleaner-termux_0.0.0_$abi.deb" old.deb
ln "release/$asset" current.deb
sha256sum iptv-cleaner runtime.test old.deb current.deb preflight.sh device.sh > hashes
remote="iptv-termux-$arch"
opts=(-o BatchMode=yes -o ForwardAgent=no -o StrictHostKeyChecking=yes -o ConnectTimeout=10)
ssh "${opts[@]}" "$remote" "bash -s -- '$abi'" < preflight.sh
stage=$(ssh "${opts[@]}" "$remote" 'umask 077; mktemp -d "$HOME/iptv-test.XXXXXXXX"')
[[ "$stage" =~ ^/data/data/com\.termux/files/home/iptv-test\.[A-Za-z0-9]{8}$ ]]
scp "${opts[@]}" iptv-cleaner runtime.test old.deb current.deb preflight.sh device.sh hashes "$remote:$stage/"
ssh "${opts[@]}" "$remote" "cd '$stage' && bash device.sh '$abi' '$GITHUB_SHA' '$GITHUB_RUN_ID' '$GITHUB_RUN_ATTEMPT'"
scp "${opts[@]}" "$remote:$stage/receipt" release/"$arch.receipt"
grep -Fxq "termux-v2 $abi $GITHUB_SHA $GITHUB_RUN_ID $GITHUB_RUN_ATTEMPT" "release/$arch.receipt"
sha256sum -c hashes
(cd release && sha256sum "$asset" "iptv-cleaner-android-$arch.tar.gz" >> "$arch.receipt")
