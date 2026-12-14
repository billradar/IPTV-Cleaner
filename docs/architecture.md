# Architecture and acceptance criteria

## Product contract
Multiple user-authorized M3U URLs or uploaded lists → normalize → deduplicate candidates → validate streams → identify channels → rank candidates → atomically publish one direct-play M3U with one eligible URL per channel. No media relay. Preserve alternates internally. XMLTV is a separate optional input/output.

## Pipeline
1. Fetch scheduler: conditional GET, bounded response size, retries, last-known-good source snapshots; per-source headers protected.
2. Parser: extended M3U attributes/options, relative URLs when base known, explicit supported protocol handling, reject HLS segment manifests.
3. Candidate store: SQLite, canonical identity separate from playback URL and headers; no aggressive URL rewriting. Channel matching based on explicit mappings, tvg-id, aliases, region/language; ambiguous matches remain separate.
4. Probe scheduler: bounded workers, per-host limits, FFprobe metadata and bounded decode samples; classify timeouts, authorization errors, stale HLS playlists, unsupported codecs and genuine successes. IPv4/IPv6 reachability measured independently.
5. Ranking: hard eligibility gates first, then historical success, stability, quality, startup latency and codec compatibility; confidence/freshness and hysteresis. Multiple profiles possible; server reachability is not equivalent to client reachability.
6. Publication: deterministic, versioned M3U snapshots, XMLTV ID alignment, atomic replacement, last-good fallback with explicit freshness. Never publish known invalid streams as healthy.
7. Administration: authenticated UI/API, source management, metrics, redacted diagnostics, manual override, backups.

## Platform contract
- Linux x86_64 (amd64) and aarch64 (arm64), native executable and OCI image for each; one multiarch image manifest.
- Go backend, SQLite driver chosen for reproducible dual-architecture builds, FFmpeg/FFprobe installed natively per platform; web UI planned.
- Non-root container, persistent data directory, Docker Compose and systemd deployment, bounded CPU/memory and network usage.

## Milestones
- M0: repository, local M3U merge prototype, synthetic parser tests, dual-arch CI.
- M1: remote input, safe fetch, persisted candidates and identity, robust parser.
- M2: stream probes, historical scores, failure isolation and recovery.
- M3: scheduled publication, HTTP subscription endpoints, EPG mapping.
- M4: admin UI, native deployment, multiarch images and release gates.

The local CLI merges extended M3U inputs. The serve mode implements remote fetch, bounded MPEG-TS probes, ranking, SQLite aggregate history, authenticated M3U/EPG and a basic admin dashboard. The remaining pipeline items above are design goals, not all implemented.
