#!/usr/bin/env bash
set -euo pipefail
arch=${1:?arch}; old=${2:?old version}; new=${3:?new version}
old_dir=$(realpath "${4:?old package directory}")
new_dir=$(realpath "${5:?new package directory}")
# Hosted Ubuntu runners only. Do not execute on an existing deployment.
[[ "${GITHUB_ACTIONS:-}" == true && "${RUNNER_ENVIRONMENT:-}" == github-hosted ]]
test ! -e /etc/iptv-cleaner
sudo apt-get install -y "$old_dir/iptv-cleaner_${old}_${arch}.deb"
if systemctl is-active --quiet iptv-cleaner; then echo "Unconfigured service started unexpectedly"; exit 1; fi
sudo python3 - <<'PY'
import json
p = "/etc/iptv-cleaner/config.json"
with open(p) as f: c = json.load(f)
# Reserved invalid domain, never a real IPTV source.
c["sources"] = ["https://invalid.invalid/fixture.m3u"]
c["listen"] = "127.0.0.1:18080"
with open(p,"w") as f: json.dump(c,f)
PY
sudo systemctl enable --now iptv-cleaner
probe() {
 for _ in {1..30}; do
   if curl -fsS http://127.0.0.1:18080/admin >/dev/null; then return 0; fi
   sleep 1
 done
 sudo systemctl status iptv-cleaner --no-pager
 return 1
}
probe
sudo mkdir -p /run/iptv-package-test
sudo chmod 0700 /run/iptv-package-test
sudo cp /etc/iptv-cleaner/config.json /etc/iptv-cleaner/environment /run/iptv-package-test/
sudo sh -c 'printf preserved >/var/lib/iptv-cleaner/package-test-sentinel'
sudo apt-get install -y "$new_dir/iptv-cleaner_${new}_${arch}.deb"
probe
systemctl is-active --quiet iptv-cleaner
sudo cmp /run/iptv-package-test/config.json /etc/iptv-cleaner/config.json
sudo cmp /run/iptv-package-test/environment /etc/iptv-cleaner/environment
sudo test -s /var/lib/iptv-cleaner/package-test-sentinel
sudo apt-get purge -y iptv-cleaner
if systemctl is-active --quiet iptv-cleaner; then echo "Service remains active after uninstall"; exit 1; fi
sudo cmp /run/iptv-package-test/config.json /etc/iptv-cleaner/config.json
sudo cmp /run/iptv-package-test/environment /etc/iptv-cleaner/environment
sudo test -s /var/lib/iptv-cleaner/package-test-sentinel
sudo rm -rf /run/iptv-package-test
