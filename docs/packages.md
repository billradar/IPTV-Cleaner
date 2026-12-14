# Native packages

Use nFPM pinned to v2.48.0 in CI. Build after the native executable:
```sh
go install github.com/goreleaser/nfpm/v2/cmd/nfpm@v2.48.0
CGO_ENABLED=0 go build -trimpath -o ./iptv-cleaner ./cmd/iptv-cleaner
bash packaging/build.sh amd64 0.1.0 ./iptv-cleaner dist
```
Use arm64 on AArch64. Package-manager dependencies include FFmpeg, FFprobe (provided by ffmpeg on Debian), SQLite, certificates, coreutils and systemd >=250. RPM uses executable-file dependencies so the distro can select ffmpeg or ffmpeg-free; some RPM distributions require optional multimedia repositories. The package does not enable or start an unconfigured service. On upgrade an active service is restarted; inactive remains inactive. Remove/purge intentionally keeps configuration/token/data. User-generated secrets are not package payloads. The repository has not selected a software license or signing key; packages are unsigned and no apt/dnf repository is provided. Use checksums and trusted GitHub Release provenance. Debian/Fedora test targets are introduced in the final stack layer; other distributions are not yet verified.
