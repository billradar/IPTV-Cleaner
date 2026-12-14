#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/../.."
arch=${1:?arm64 or amd64}
case "$arch" in
  arm64) target=aarch64-linux-android ;;
  amd64) target=x86_64-linux-android ;;
  *) echo 'Unsupported Android ABI' >&2; exit 2 ;;
esac
ndk=${ANDROID_NDK_HOME:?Set ANDROID_NDK_HOME to NDK 29.0.14206865}
grep -Fxq 'Pkg.Revision = 29.0.14206865' "$ndk/source.properties"
cc="$ndk/toolchains/llvm/prebuilt/linux-x86_64/bin/${target}28-clang"
test -x "$cc"
sha="$(git rev-parse HEAD)"
[[ "$sha" == "${GITHUB_SHA:-$sha}" && -z "$(git status --porcelain)" ]] || {
  echo 'Expected a clean exact checkout' >&2; exit 1
}
dir="dist/android-$arch"
mkdir -p "$dir"
build() {
  CC="$cc" CGO_ENABLED=1 GOOS=android GOARCH="$arch" go "$@"
}
flags=(-buildmode=pie -trimpath -buildvcs=true '-ldflags=-linkmode external -extldflags=-Wl,-z,max-page-size=16384')
build build "${flags[@]}" -o "$dir/iptv-cleaner" ./cmd/iptv-cleaner
go run ./packaging/android/verify "$dir/iptv-cleaner" "$arch" "$sha"
# Same build flags; never include the test executable in packages.
build test -c "${flags[@]}" -o "$dir/runtime.test" ./cmd/iptv-cleaner
