# Deployment (Linux amd64 and arm64)

Draft deployment configuration; verify CI and smoke tests before production use. Requires Linux x86_64 or aarch64, FFmpeg and FFprobe. No proxying or transcoding of client video streams.

## Docker Compose

From the repo root, copy deploy/config.container.example.json to config.json and add authorized source URLs. Make the config readable by container UID 65532 without making it world readable (for example root-owned, group 65532, mode 0640 on native Linux). Create data owned by 65532:65532, mode 0700. Create .env with IPTV_TOKEN set to a random value of at least 24 characters (openssl rand -hex 24), mode 0600. Do not commit config or .env. Run docker compose up -d --build. Host port binds only loopback. Use a trusted TLS reverse proxy if remote access is needed.

## Native systemd

Build with go build -trimpath -o iptv-cleaner ./cmd/iptv-cleaner on either architecture. Install ffmpeg from the OS package manager, copy executable to /usr/local/bin, and create /etc/iptv-cleaner (root-owned). Copy deploy/config.systemd.example.json to /etc/iptv-cleaner/config.json, set authorized sources. The DynamicUser must read the config: use systemd LoadCredential or a separate non-secret config plus private source management for confidential URLs; the example unit currently requires readable config (do not use this example for private URLs until credentials support is configured). Create /etc/iptv-cleaner/environment as root with mode 0600 containing IPTV_TOKEN=...; systemd loads it. Install deploy/iptv-cleaner.service in /etc/systemd/system/ and run systemctl daemon-reload then systemctl enable --now iptv-cleaner.

## Check

GET /healthz indicates presence of a snapshot only. GET /best.m3u and /epg.xml require Authorization: Bearer TOKEN. X-Playlist-Generated indicates playlist age. Initial refresh can take time depending on candidate count. Review logs with docker compose logs or journalctl -u iptv-cleaner. Keep port private; do not expose tokens or generated playlists in logs.

The defaults use two probe workers and cap CPU/memory; tune for small boards. The host's network must reach the sources; client reachability can differ. Restrict egress and isolate media probes as defense in depth.
