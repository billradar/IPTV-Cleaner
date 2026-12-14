# Release automation

Public release policy: scheduled Nightly at 00:00 UTC (08:00 China time) publishes an immutable prerelease named nightly-RUN_ID after native AMD64/ARM64 tests, race/vet, CLI and native container smoke checks, multiarch OCI build and verified artifact bundle. Nightlies do not replace the latest stable release. Manual Nightly uses the same policy. Each release includes two binary archives, source archive and SHA-256 checksums. No GHCR push is configured; OCI builds are verification only.

Manual dispatch on main:
- nightly (default): publish a public prerelease.
- build-only: validate and create temporary artifacts without any release.
- stable: explicitly authorize a public stable release, with a new semantic version tag vMAJOR.MINOR.PATCH.
- stable-draft: optional manual-review mode, creates an unpublished draft.

All publish modes require successful gates. The workflow stages verified assets in a draft, validates the exact asset set, and immediately publishes automatically except in stable-draft mode. This internal staging avoids exposing incomplete assets and does not require a separate manual approval. Existing tags/releases are never intentionally overwritten. Stable is never scheduled. Artifact retention remains one day; public release assets persist. No private sources or tokens are included. Use source.tar.gz for Docker Compose rather than the binary-only bundle.

Format-aware checkout is required for this public SHA-256 Git repository and verifies the exact event commit. CI removes temporary build files; release jobs retain verified artifacts for one day. Successful build tests do not prove production deployment or long-term live-source behavior. The service remains an MVP.

Native distribution integration: each release contains nine files (two tarballs, two DEB, two RPM, source.tar.gz, install.sh and checksums.sha256). Both architectures must build nFPM packages, test fresh install/upgrade/removal in Debian 13 and Fedora 44 containers, and test real systemd startup/upgrade/removal on Ubuntu hosted runners. Nightly uses package version 0.0.RUN_NUMBER; stable uses the requested numeric version (0.0.0 is reserved for test upgrades). No actual RPM systemd PID 1 test yet. No package signatures or license selection yet. See docs/install.md. This nine-file set is the Linux release baseline; see the optional Android gate below.

## Android and Termux gates

Integration CI on the Android stack tip and main keeps ordinary Linux and
OCI checks. It adds separate NDK r29 builds and Termux package inspection
for arm64 and amd64, rejects wrong machine/commit/DEB contents and exercises
an Android 9 x86_64 emulator with synthetic CLI, TLS/redirect, resolver,
address policy, HTTP handler and private-temp fixtures. That emulator has
no Termux or media tools. An emulator failure is visible; cross-compilation
and host-side script fixtures never qualify an Android release.

Both Nightly and Stable use the same additive gate. With no explicit lab
opt-in, or if a lab job fails, the original nine-file Linux set remains
available and the release notes state Android was excluded. A successful
lab matrix must provide both complete same-run, same-attempt receipts, the
exact Git commit and the SHA-256 digests of the tested files. A receipt
mismatch or malformed payload blocks bundling rather than publishing
ambiguous data. The gate checks Android ELF/buildinfo and the entire DEB
payload again, then admits only the following *additional* files into the
shared checksums.sha256 manifest:

- iptv-cleaner-android-arm64.tar.gz
- iptv-cleaner-android-amd64.tar.gz
- iptv-cleaner-termux_VERSION_aarch64.deb
- iptv-cleaner-termux_VERSION_x86_64.deb

The publication job reconstructs the allowlist and independently compares
the manifest and actual names before staging a draft. The temporary
qualified files and receipts have one day of artifact retention. No private
runtime files, fixtures or tests are release assets. CI never deploys an APK.

### Provisioning the optional release lab (maintainer only)

Do not enable this on a public/shared runner pool or use personal phones.
The label is not a security boundary. Use isolated, ephemeral Linux x64
runners, restricted at infrastructure level to this repository's approved
main release workflow, a protected main-only termux-release-lab environment,
clean workspace/tool caches, NDK r29 under ANDROID_HOME/ndk, Git SHA-256,
Go, Python 3.11+, dpkg-deb and OpenSSH. If those restrictions are unavailable,
leave IPTV_TERMUX_LAB unset. Only after provisioning and reviewing the lab
may the maintainer label the runner iptv-termux-lab and set that repository
variable to enabled. No secrets, runner settings or server configuration
are provisioned by this repository.

On the lab runner configure non-interactive OpenSSH aliases iptv-termux-arm64
and iptv-termux-amd64 with pinned host keys and isolated routes to fresh
disposable Android devices (no public SSH exposure). Preinstall classic
Termux, openssh, curl, coreutils, grep, diffutils, the package dependencies
and a running termux-services supervisor. The Termux home marker
.iptv-disposable-lab must contain exactly IPTV-Cleaner test only. Never use
an existing installation. Each test runs the same-build Android Go test
binary with synthetic FFmpeg/FFprobe/SQLite, network and TLS fixtures,
installs a test version, upgrades, checks retained state, exercises the
real CLI, Web admin and runit lifecycle, removes the package and verifies
retention. Recreate disposable devices after each run, including failures.
No wake locks, root commands, SELinux changes or Android settings changes.
Results do not establish long-term battery behavior, DNS64 operation or
compatibility with arbitrary ROMs.

The SSH session must expose the actual TERMUX_APK_RELEASE (GITHUB or
F_DROID), PREFIX and HOME. Also install jq on the lab devices. The read-only
guard checks the exact opt-in marker, user, prefix, edition, ABI, API, SELinux
and absence of existing installations before staging and again on the device.
Leave the lab disabled if the true app environment cannot be established.

Provide a **lab-local synthetic HTTPS fixture**. Put just its lower-case DNS
hostname in $HOME/.iptv-fixture-host on each disposable device. Use a dedicated
maintainer-controlled DNS name, an address from the lab's publicly routable
range, and a valid certificate trusted by unmodified Termux CA roots. Route
it inside the isolated lab and restrict test egress to the fixture and DNS.
Do not point it at a subscriber feed or exempt private IPs from SSRF checks.
On that host serve these two static files under /iptv-test/ without redirects:

    printf '#EXTM3U\n#EXTINF:-1,Fixture\nsample.ts\n' > fixture.m3u
    ffmpeg -v error -f lavfi -i color=size=320x240:rate=25:color=blue \
      -t 1 -c:v mpeg2video -threads 1 -f mpegts sample.ts

Qualification requires a successful service refresh of this fixture through
the normal resolver and TLS stack, authenticated status and playlist output,
an actual SQLite sample-count increase across active upgrade, a disabled
reinstall, restart, enable/disable and active removal with retained state.
The baseline upgrade package uses the same source under a lower version;
this is a lifecycle check, not migration testing from an older codebase.
IPv4 and IPv6 loopback tests are not proof of external dual-stack routing.
The device receipt records API, ABI, edition, test scope and hashes of the
tested DEB and executable; the bundle job compares them to the release DEB
and the executable inside its tarball as well as the archive hashes.
