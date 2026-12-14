"""Admit a complete *same workflow attempt* lab result, never a cross-build."""
import hashlib
import os
from pathlib import Path
import re
import shutil
import subprocess
import sys
import tarfile
import tempfile


def require(condition, message):
    if not condition:
        raise SystemExit("Android qualification failed: " + message)


def digest(path):
    with path.open("rb") as f:
        return hashlib.file_digest(f, "sha256").hexdigest()


def verify_receipt(receipt, abi, sha, run, attempt, binary, deb, archive):
    lines = receipt.read_text(encoding="ascii").splitlines()
    require(len(lines) == 7 and lines[0] == f"termux-v2 {abi} {sha} {run} {attempt}",
            "unexpected lab run or attempt")
    device = re.fullmatch(r"device ([1-9][0-9]{1,2}) (F_DROID|GITHUB) enforcing nonroot", lines[1])
    require(device and int(device[1]) >= 28, "device API, Termux edition or policy")
    require(lines[2] == "passed cli admin auth dns https-ca ipv4 ipv6 ssrf ffmpeg ffprobe sqlite "
            "runit active-upgrade disabled-reinstall active-remove retention", "incomplete scope")
    # First two hashes came back from the device. Check the extracted bytes,
    # not just hashes of the independently wrapped release archives.
    require(lines[3:] == [f"{digest(binary)}  iptv-cleaner", f"{digest(deb)}  current.deb",
                          f"{digest(deb)}  {deb.name}", f"{digest(archive)}  {archive.name}"],
            "device or release asset digest mismatch")


def validate(source, version, sha, run, attempt):
    require(re.fullmatch(r"[0-9]+\.[0-9]+\.[0-9]+", version), "version")
    require(re.fullmatch(r"[0-9]+", run) and re.fullmatch(r"[0-9]+", attempt), "run identity")
    require(subprocess.check_output(["git", "rev-parse", "HEAD"], text=True).strip() == sha,
            "checkout mismatch")
    assets, allowed = [], set()
    for arch, abi in (("arm64", "aarch64"), ("amd64", "x86_64")):
        deb = source / f"iptv-cleaner-termux_{version}_{abi}.deb"
        archive = source / f"iptv-cleaner-android-{arch}.tar.gz"
        receipt = source / f"{arch}.receipt"
        for path in (deb, archive, receipt):
            require(path.is_file() and not path.is_symlink(), "missing or unsafe input")
            allowed.add(path)
        with tempfile.TemporaryDirectory() as tmp, tarfile.open(archive, "r:gz") as tf:
            entries = tf.getmembers()
            require(len(entries) == 1, "unexpected archive contents")
            member = entries[0]
            require(member.name == "iptv-cleaner" and member.isfile()
                    and member.mode == 0o755 and 0 < member.size < (100 << 20), "binary metadata")
            binary = Path(tmp) / "iptv-cleaner"
            binary.write_bytes(tf.extractfile(member).read())
            verify_receipt(receipt, abi, sha, run, attempt, binary, deb, archive)
            subprocess.run(["python3", "packaging/termux/check.py", deb, arch,
                            version, binary, sha], check=True)
        assets.extend((deb, archive))
    require(set(source.iterdir()) == allowed, "unexpected lab files")
    return assets


if __name__ == "__main__":
    src, dst = map(Path, sys.argv[1:])
    incoming = validate(src, os.environ["PKG_VERSION"], os.environ["GITHUB_SHA"],
                        os.environ["GITHUB_RUN_ID"], os.environ["GITHUB_RUN_ATTEMPT"])
    for asset in incoming:
        require(not (dst / asset.name).exists(), "asset collision")
        shutil.copyfile(asset, dst / asset.name)
