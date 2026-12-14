# Release automation

Public release policy: scheduled Nightly at 00:00 UTC (08:00 China time) publishes an immutable prerelease named nightly-RUN_ID after native AMD64/ARM64 tests, race/vet, CLI and native container smoke checks, multiarch OCI build and verified artifact bundle. Nightlies do not replace the latest stable release. Manual Nightly uses the same policy. Each release includes two binary archives, source archive and SHA-256 checksums. No GHCR push is configured; OCI builds are verification only.

Manual dispatch on main:
- nightly (default): publish a public prerelease.
- build-only: validate and create temporary artifacts without any release.
- stable: explicitly authorize a public stable release, with a new semantic version tag vMAJOR.MINOR.PATCH.
- stable-draft: optional manual-review mode, creates an unpublished draft.

All publish modes require successful gates. The workflow stages verified assets in a draft, validates the exact asset set, and immediately publishes automatically except in stable-draft mode. This internal staging avoids exposing incomplete assets and does not require a separate manual approval. Existing tags/releases are never intentionally overwritten. Stable is never scheduled. Artifact retention remains one day; public release assets persist. No private sources or tokens are included. Use source.tar.gz for Docker Compose rather than the binary-only bundle.

Format-aware checkout is required for this public SHA-256 Git repository and verifies the exact event commit. CI removes temporary build files; release jobs retain verified artifacts for one day. Successful build tests do not prove production deployment or long-term live-source behavior. The service remains an MVP.

Native distribution integration: each release contains nine files (two tarballs, two DEB, two RPM, source.tar.gz, install.sh and checksums.sha256). Both architectures must build nFPM packages, test fresh install/upgrade/removal in Debian 13 and Fedora 44 containers, and test real systemd startup/upgrade/removal on Ubuntu hosted runners. Nightly uses package version 0.0.RUN_NUMBER; stable uses the requested numeric version (0.0.0 is reserved for test upgrades). No actual RPM systemd PID 1 test yet. No package signatures or license selection yet. See docs/install.md. The current CI allowlist includes main and the package stack tip.
