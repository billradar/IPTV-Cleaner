# Engineering rules

When Codex contributes to a change, preserve the original author and other co-authors. Include the following trailer exactly once in the final trailer block of the commit or squash message, separated from the body by a blank line.

    Co-authored-by: Codex <noreply@openai.com>

- Linux AMD64 and ARM64 are mandatory, equal release targets. Avoid architecture-specific assumptions; test on both natively before releases.
- The service generates playlists; never introduce continuous video relaying or transcoding without a separate approved design.
- Preserve signed URLs, query strings and playback options. Never log secrets or commit private subscriptions.
- Do not label unchecked streams as best or healthy. Keep last known good output on source failures; publish atomically after validation.
- HTTP fetch/probe design must mitigate SSRF, DNS rebinding, redirects to private networks, unbounded data, subprocess hangs and excessive concurrency. LAN access must be explicitly enabled by administrators.
- Use synthetic fixtures; CI must not depend on third-party live streams.
- Run gofmt, go vet and go test before submission. Require native AMD64 and ARM64 build/smoke checks, plus multiarch image checks before release.
- Do not merge PRs without maintainer approval. Public Nightly prereleases may publish automatically after all gates pass. Stable releases require an explicit maintainer-requested version and manual stable dispatch; never publish stable from a schedule.
