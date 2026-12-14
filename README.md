# IPTV Cleaner

Self-hosted IPTV playlist aggregation, validation, deduplication and quality ranking service.

## Goal

Combine user-provided M3U subscriptions into one clean, automatically refreshed M3U playlist with one preferred stream per verified channel. Clients connect directly to the original streams; the service does not relay or transcode video.

## Target platforms (required)

- Linux AMD64 (`linux/amd64`, x86_64)
- Linux ARM64 (`linux/arm64`, aarch64)

Both architectures are first-class targets for native binaries, Docker images and CI verification. The planned stack is Go, SQLite, FFmpeg/FFprobe, and a web administration interface. Use bounded concurrency for small ARM servers.

## Development status

Development MVP: remote M3U aggregation, conservative channel matching, bounded media sample probes, and scheduled authenticated best.m3u publication. See [service usage and limitations](docs/service-mvp.md). Production readiness and native CI verification are pending.

See [integration audit](docs/integration-audit.md), [deployment](docs/deployment.md), [admin](docs/admin.md), [SQLite](docs/sqlite.md) and [release gates](docs/release.md). Native CI remains required before release.

Only add subscriptions and streams you are authorized to access. Never commit private URLs or tokens.

Native installation: see [DEB/RPM packages](docs/packages.md) and [verified installer](docs/install.md). Package validation is required before publishing.

Android API 28+ (native Bionic arm64/amd64) and Termux service installation:
[one-command installer, setup and limitations](docs/android.md#installation-and-updates). Android assets are not published
until a real device lab qualifies both architectures.
