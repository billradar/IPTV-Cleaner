# Android Bionic / Termux

Native command-line program, not an APK. Target: 64-bit ARM or x86 Android
API 28 or newer and a working, supported Termux installation. No root, Linux
guest, SELinux changes or system partition writes. All packages are specific
to the standard Termux app's primary-user prefix. A renamed app, secondary
Android user or different prefix needs a separate build. Install and execute
in app-private storage, **not** shared/external storage. Other apps on the
same phone can reach loopback: keep the token private.

## Installation and updates

On classic Termux (F-Droid or GitHub, non-root, Android API 28+), install
curl first with `pkg install curl` if needed. In [GitHub Releases], check
that your chosen public release lists a Termux DEB for your ABI. Once the
installer below is on `main` and a qualified stable package is published,
review [install.sh] and paste this in Termux:

```sh
curl -qfL --proto '=https' --proto-redir '=https' \
  -o "$HOME/iptv-cleaner-install.sh" \
  https://raw.githubusercontent.com/billradar/IPTV-Cleaner/main/install.sh \
  && bash "$HOME/iptv-cleaner-install.sh" --yes
```

Omit `--yes` to keep the normal apt confirmation. The default is `latest`
(stable). To target a particular published stable or Nightly, pass its
exact tag, for example `bash "$HOME/iptv-cleaner-install.sh" --yes v1.2.3`
or use `nightly-RUN_ID` in place of `v1.2.3`. Latest does not automatically
fall back to Nightly. You can also use `install.sh` from the chosen
qualified release after inspecting it and checking its checksum.

The installer verifies the selected package against that release's SHA-256
manifest and checks its package name, ABI and version before running apt.
The manifest detects corruption; it is not an independent signature. No
system-wide upgrade, package removal, automatic downgrade or service
enablement is requested. If no qualified asset is published, it stops
without installing anything: do not substitute a Linux package.

[GitHub Releases]: https://github.com/billradar/IPTV-Cleaner/releases
[install.sh]: https://github.com/billradar/IPTV-Cleaner/blob/main/install.sh

The package name is iptv-cleaner-termux; never install a Debian Linux DEB.
Termux dpkg uses aarch64 / x86_64 literally; Debian's underscore warning on
the packaging host is expected. The separate dpkg-deb builder avoids generic
Linux nFPM ABI conversion and the cost of building an Android toolchain in
the Termux package repository. It embeds the fixed /data/data/com.termux/files/usr
prefix. Installation depends on ffmpeg (including ffprobe), sqlite (sqlite3),
ca-certificates, bash, coreutils and termux-services (runit). The same installer
upgrades without regenerating configuration, keys or data. Moving from a newer
stable package to a lower-numbered Nightly is not an automatic downgrade.

### Configure and start after installation

The default service is **down** on a fresh install. Supply at least one authorized public HTTPS
source in $PREFIX/etc/iptv-cleaner/config.json. The private environment file
in that directory contains a random IPTV_TOKEN. Do not copy it into shell
arguments, logs or public issues. No user config or token ships in the DEB.
State lives in $PREFIX/var/lib/iptv-cleaner. The service runs in the foreground
under runit and uses $TMPDIR (normally $PREFIX/tmp), including for SQLite.

Restart the Termux shell once after installing termux-services, then:

    sv up iptv-cleaner                 # start this session
    sv status iptv-cleaner
    sv -w 15 restart iptv-cleaner
    sv -w 15 stop iptv-cleaner
    sv-enable iptv-cleaner             # opt in to automatic startup
    sv-disable iptv-cleaner            # stop and disable automatic startup
    tail -n 50 "$PREFIX/var/log/iptv-cleaner/current"
    apt remove iptv-cleaner-termux    # stop only this service; preserve private data

The service entry is $PREFIX/var/service/iptv-cleaner. Use only runit, not
a second background copy or PID file. Open http://127.0.0.1:8080/admin in
your local browser. If desired, manually configure Termux:Boot to source
$PREFIX/etc/profile.d/start-services.sh in ~/.termux/boot/start-services.
No extra app is installed by this project. Doze, power management, heat,
background limits and Android force-stop can delay refreshes or kill the
whole app; runit cannot revive Termux after a force-stop. No automatic wake
lock or power-policy changes. If you deliberately use termux-wake-lock for
a session, monitor heat and discharge and use termux-wake-unlock afterwards.

## Manual CLI and service

For CLI-only use extract the correct Android archive into your Termux home
and run ./iptv-cleaner first.m3u second.m3u > merged.m3u. For manual service
use with the dependencies above, supply IPTV_TOKEN privately, set SSL_CERT_FILE
to $PREFIX/etc/tls/cert.pem, and use ./iptv-cleaner serve CONFIG.json. Don't
run manually alongside the managed copy. Default concurrency is two workers,
at most two media subprocesses at once, refresh every 7200 seconds, timeout
7200 seconds (adjust refresh_timeout_seconds for candidate count), snapshot
TTL 21600 seconds. No continuous relay. TCP/DNS, private-network protection,
redirect checks, TLS verification, HLS limits and ranking are shared with
Linux. Restricted networks or IPv6-only DNS64 can fail closed; don't disable
SSRF checks. FFmpeg allocation flags are not a whole-process memory limit.

Build on Linux x86_64 with Go from go.mod and official NDK 29.0.14206865.
Set ANDROID_NDK_HOME, then run bash packaging/android/build.sh arm64 (or
amd64) from a clean commit. CGO is intentional: Android amd64 needs external
linking, and both ABIs use Bionic DNS. Native ELF inspection is not a device test.
See packaging/termux/build.sh for the separate package builder.

Target the classic Termux application from F-Droid or the upstream GitHub
release. The Play edition and builds subject to restrictions on executing
files in the app directory have not been qualified. Go launches FFmpeg,
FFprobe and SQLite directly; do not rely on shell wrappers to bypass an
Android execution denial. See the [release lab requirements](release.md).
