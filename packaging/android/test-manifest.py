#!/usr/bin/env python3
"""Exercise bundle/publish file-set checks on synthetic data. Never run gh."""
import os
from pathlib import Path
import subprocess
import tempfile
import textwrap

src = Path(".github/workflows/release.yml").read_text()
source, publisher = src.split("\n  publish:\n")
capture = source.split('          (cd dist && bash -c \'', 1)[1].split("          ')", 1)[0]
publisher = publisher.split("          # Refuse to overwrite", 1)[0]
preflight = "set -euo pipefail\n" + textwrap.dedent(
    publisher[publisher.index("          assets=("):])
assert "gh " not in preflight
for mobile in ("yes", "no"):
    with tempfile.TemporaryDirectory() as tmp:
        root = Path(tmp)
        dist = root / "dist"
        dist.mkdir()
        env = {"MOBILE": mobile, "PKG_VERSION": "1.2.3", "PATH": os.environ["PATH"]}
        files = ["source.tar.gz", "install.sh"]
        for arch, abi in (("amd64", "x86_64"), ("arm64", "aarch64")):
            files.extend([f"iptv-cleaner-linux-{arch}.tar.gz",
                          f"iptv-cleaner_1.2.3_{arch}.deb",
                          f"iptv-cleaner-1.2.3-1.{abi}.rpm"])
            if mobile == "yes":
                files.extend([f"iptv-cleaner-android-{arch}.tar.gz",
                              f"iptv-cleaner-termux_1.2.3_{abi}.deb"])
        for filename in files:
            (dist / filename).write_text(filename)
        subprocess.run(["bash", "-c", capture], cwd=dist, env=env, check=True)

        def verify(expected):
            p = subprocess.run(["bash", "-c", preflight], cwd=root,
                               env=env, capture_output=True)
            if (p.returncode == 0) != expected:
                raise SystemExit(f"unexpected manifest decision: {mobile=} {expected=}")

        verify(True)
        manifest = dist / "checksums.sha256"
        saved = manifest.read_bytes()
        manifest.write_bytes(saved + saved)
        verify(False)
        manifest.write_bytes(saved)
        extra = dist / "extra"
        extra.touch()
        verify(False)
        extra.unlink()
        member = dist / files[-1]
        member.write_text("modified")
        verify(False)
        member.unlink()
        verify(False)
print("Linux-only and qualified-Android manifest fixtures passed")
