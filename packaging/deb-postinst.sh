#!/bin/sh
set -eu
if [ "${1:-}" = configure ]; then
  /usr/lib/iptv-cleaner/init-config
  if [ -d /run/systemd/system ]; then
    systemctl daemon-reload
    if [ -n "${2:-}" ]; then systemctl try-restart iptv-cleaner.service; fi
  fi
fi
