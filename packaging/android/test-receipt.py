#!/usr/bin/env python3
"""Receipt parser contracts only: no device claims or real artifacts."""
from pathlib import Path
import tempfile
from qualify import verify_receipt, digest

with tempfile.TemporaryDirectory() as tmp:
    binary, deb, archive, receipt = (Path(tmp) / suffix for suffix in ("exe", "deb", "tar", "test"))
    for item in binary, deb, archive:
        item.write_text(item.name)
    sha = "a" * 64
    for abi in "x86_64", "aarch64":
        specimen = (
            f"termux-v2 {abi} {sha} 42 2\n"
            "device 28 F_DROID enforcing nonroot\n"
            "passed cli admin auth dns https-ca ipv4 ipv6 ssrf ffmpeg ffprobe sqlite "
            "runit active-upgrade disabled-reinstall active-remove retention\n"
            f"{digest(binary)}  iptv-cleaner\n{digest(deb)}  current.deb\n"
            f"{digest(deb)}  deb\n{digest(archive)}  tar\n"
        )

        def check(content):
            receipt.write_text(content)
            verify_receipt(receipt, abi, sha, "42", "2", binary, deb, archive)

        check(specimen)
        for old, new in [(abi, "amd64"), (" 42 ", " 43 "), (" 2\n", " 1\n"),
                         (sha, "b" * 64), ("device 28", "device 27"), ("F_DROID", "GOOGLE_PLAY_STORE"),
                         ("https-ca ", ""), ("active-remove ", ""), ("termux-v2", "cross-only"),
                         ("nonroot", "root"), ("enforcing", "permissive"),
                         (digest(binary), "0" * 64), (digest(deb), "0" * 64),
                         (digest(archive), "0" * 64), ("  tar", "  tar\nextra")]:
            try:
                check(specimen.replace(old, new, 1))
            except SystemExit:
                continue
            raise SystemExit(f"accepted invalid receipt fixture: {old}")
print("Device receipt scope, identity and digest parser fixtures passed")
