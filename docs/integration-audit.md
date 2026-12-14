# Stack #2–#9 integration audit

Base: 862cfcb9216ed47b86870fa8ea4956929d3031b1a98f86d94468a4167cfb3ce0. All eight PRs form a linear parent chain. Push and pull_request runs both failed in actions/checkout with missing remote commit/ref; no successful native code validation follows from these runs.

## Changes
- CI fetches the named ref then checks out and verifies the exact event SHA; failure remains fatal. No fallback to a different revision or skipped checkout. Push CI on main and current stack tip only in this workflow revision; existing lower branch workflow revisions remain unchanged.
- Both playlist and EPG enforce a configurable freshness deadline (default six hours). A complete probe cycle with no verified candidates marks the old playlist unavailable while retaining the file. A successful publication clears the marker. EPG older than the current playlist is not served.
- Configurable full-refresh timeout (default two hours, up to 24 hours). A timed-out incomplete scan fails closed for publication; does not label untested channels failed. Very large lists still need incremental probing in a follow-up.
- Restrict literal private/localhost URLs earlier and cap FFmpeg individual allocations. This is defense in depth, not a complete sandbox.
- Bound retained EPG entries, disable SQLite startup rc, clear admin state on empty token, correct binary package instructions and remove CI build products after checks.
- Synthetic expiry/auth tests added. Native race/vet/build and OCI gates remain mandatory. gofmt diagnostics are not a formatting gate until the repository is normalized.

## Remaining blockers
- Verify remote Git visibility and the exact-SHA checkout on actual GitHub runners. Do not merge until native AMD64, ARM64 and OCI CI is green. If the named ref is not visible on git transport, repair the ref from a real authenticated git client and rerun; do not change the expected SHA.
- Full gofmt and Go tests, SQLite CLI integration, native container/systemd smoke are pending. Offline FFmpeg invocation was independently tested against a synthetic MPEG-TS sample, not the complete Go application.
- Header-dependent streams, fMP4, encrypted HLS, actual freeze/sequence validation, client-specific IPv4/IPv6 scoring, incremental probing, source editing, per-source fault isolation and jointly transactional M3U/EPG publication remain incomplete.
- Stable is manual draft only; no GHCR publication. No license selected yet.
