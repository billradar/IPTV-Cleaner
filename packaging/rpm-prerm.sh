#!/bin/sh
set -eu
if [ "${1:-1}" -eq 0 ] && [ -d /run/systemd/system ]; then
  systemctl stop iptv-cleaner.service
  systemctl disable iptv-cleaner.service
fi
