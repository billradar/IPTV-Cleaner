#!/bin/sh
set -eu
if [ -d /run/systemd/system ]; then systemctl daemon-reload; fi
# Intentionally retain administrator config, token and all persistent data,
# including on dpkg purge. Explicit data deletion is a separate operation.
