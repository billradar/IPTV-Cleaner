# Service MVP

Run from the repository with Go 1.25 and ffmpeg/ffprobe installed:

    go build -o iptv-cleaner ./cmd/iptv-cleaner
    cp config.example.json config.json
    # Edit sources to authorized M3U URLs.
    export IPTV_TOKEN="$(openssl rand -hex 24)"
    ./iptv-cleaner serve config.json

Retrieve via curl with the Authorization: Bearer header (clients must support custom headers):

    curl -H "Authorization: Bearer $IPTV_TOKEN" http://127.0.0.1:8080/best.m3u

Only the resulting list is served, never the video. The health endpoint checks snapshot presence only, and X-Playlist-Generated reports snapshot age. A failed source fetch or zero successful channels retains the prior snapshot, which can be stale. One worker pool, per-host limits, public HTTP(S) endpoints only, redirect/DNS checks and offline MPEG-TS decoding. A successful candidate has at least one decoded video frame; this is not proof of continuous stability or channel content identity. Current ranking uses resolution then sample download time. It does not yet use historical reliability. HLS support is restricted to unencrypted MPEG-TS media playlists and the first variant of simple masters; fMP4, encrypted, ended, header-dependent and other stream types are excluded. No EPG or database yet. Explicit IDs and conservative group/name fallback are used; no fuzzy matching yet. Do not expose the HTTP listener without TLS/access controls. Protect config and data directories; they may contain signed URLs. Deploy with restricted network egress and process resource limits as defense in depth. This MVP is not production-hardened.

Docker: mount configuration read-only and a writable directory owned by UID 65532, set IPTV_TOKEN and set listen to 0.0.0.0:8080 in the container only; publish the port to host loopback.

Integration audit update: max_snapshot_age_seconds defaults to 21600 and refresh_timeout_seconds defaults to 7200. Available sources are processed when others fail; partial publication is marked degraded. If every source fetch fails, the previous output remains available only until expiry. If all sources are fetched and no candidates validate, the old playlist is retained on disk but withheld. EPG older than the current M3U is withheld. Service mode skips unsupported stream URI schemes in mixed lists. SQLite CLI is now a required runtime dependency.
