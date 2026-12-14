#!/bin/sh
set -eu
/usr/lib/iptv-cleaner/init-config
if [ -d /run/systemd/system ]; then
  systemctl daemon-reload
  if [ "${1:-1}" -gt 1 ]; then systemctl try-restart iptv-cleaner.service; fi
fi
