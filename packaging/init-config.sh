#!/bin/sh
set -eu
umask 077
[ "$(id -u)" = 0 ] || { echo "Run as root" >&2; exit 1; }
dir=/etc/iptv-cleaner
template=/usr/share/iptv-cleaner/config.default.json
[ ! -L "$dir" ] || { echo "Refusing symlink config directory" >&2; exit 1; }
install -d -m 0700 -o root -g root "$dir"
# Never overwrite existing config, token, or administrator-managed symlinks.
create_once() (
  dest=$1
  kind=$2
  if [ -e "$dest" ] || [ -L "$dest" ]; then exit 0; fi
  tmp=$(mktemp "$dir/.init.XXXXXX")
  trap 'rm -f "$tmp"' EXIT HUP INT TERM
  case "$kind" in
    config) cat "$template" > "$tmp" ;;
    token)
      token=$(od -An -N32 -tx1 /dev/urandom | tr -d ' \n')
      [ "${#token}" -eq 64 ]
      printf 'IPTV_TOKEN=%s\n' "$token" > "$tmp"
      ;;
  esac
  chmod 0600 "$tmp"
  # Atomic no-clobber publication; competing initialization is harmless.
  if ! ln "$tmp" "$dest"; then
    [ -e "$dest" ] || [ -L "$dest" ] || exit 1
  fi
)
create_once "$dir/config.json" config
create_once "$dir/environment" token
