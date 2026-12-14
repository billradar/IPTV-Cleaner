#!/bin/sh
set -eu
if [ "${1:-}" = remove ] && [ -d /run/systemd/system ]; then
  systemctl stop iptv-cleaner.service
  systemctl disable iptv-cleaner.service
fi
