# Release automation

After merging to main, Nightly is scheduled at 00:00 UTC (08:00 China time) and can also be manually dispatched. It runs native AMD64/ARM64 tests, race checks, vet, CLI and native container smoke tests plus a multiarch OCI build. It produces a verified temporary artifact bundle with both binary archives, source and SHA-256 checksums; no release or registry push for Nightly.

Stable: manually dispatch on main with mode stable-draft and a new semantic version tag (vMAJOR.MINOR.PATCH). All build/verification jobs must succeed before the draft job runs. The draft job refuses an existing tag/release, verifies checksums again and creates an unpublished GitHub draft. The maintainer must review and publish manually. No automatic stable publication or GHCR push is configured. OCI builds are verification only. Artifact retention is one day. CI concurrency cancels redundant runs for the same ref, not unrelated refs. Lower stack branches retain their existing workflow until merged/rebased; this is not a top-only CI policy.

Release readiness requires successful tests on both native runners, deployment smoke review and gofmt cleanup. The service remains an MVP until security and live-source behavior are validated.

Audit update: the current CI workflow only triggers on pushes to main and stack/release-automation (and manual dispatch). Existing lower branches retain their old triggers; this is not retroactive. CI removes binary and OCI temporary files, while release workflows retain verified artifacts for one day. Named-ref checkout is followed by exact event SHA verification, and the binary-only archive no longer includes a Compose file that requires missing source code. Use source.tar.gz for Compose.

Checkout root-cause update: Git transport reported SHA-1/SHA-256 mismatch. CI/release use a format-aware Git initialization and public named-ref fetch, followed by exact SHA verification. The current public repository is required for unauthenticated fetch. Hosted runner tests remain mandatory.
