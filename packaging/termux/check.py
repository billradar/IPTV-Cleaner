"""Validate exact DEB content without extracting paths or executing scripts."""
import io
from pathlib import Path
import re
import subprocess
import sys
import tarfile


def require(ok, what):
    if not ok:
        raise SystemExit("Termux package rejected: " + what)


def verify_tar(data, files, controls=False):
    dirs = {str(d) for name in files for d in Path(name).parents}
    seen = set()
    with tarfile.open(fileobj=io.BytesIO(data), mode="r:") as tar:
        for entry in tar:
            name = entry.name.removeprefix("./").rstrip("/") or "."
            require(name not in seen, "duplicate entry")
            seen.add(name)
            if entry.isdir():
                mode = 0o700 if "iptv-cleaner" in Path(name).parts else 0o755
                require(name in dirs and entry.mode == mode, "directory")
                continue
            require(entry.isfile() and name in files, "unexpected entry")
            mode, expected = files[name]
            require(entry.mode == mode and entry.uid == entry.gid == 0, "metadata")
            actual = tar.extractfile(entry).read()
            if controls and name == "control":
                require(b"\n " not in actual, "folded control")
                keys = [s.split(":")[0] for s in actual.decode().splitlines()]
                require(len(keys) == len(set(keys)) and set(keys) == {
                    "Package", "Version", "Architecture", "Maintainer", "Depends",
                    "Conflicts", "Section", "Priority", "Homepage", "X-Source-Commit",
                    "Description"}, "control fields")
            else:
                require(actual == expected.read_bytes(), "payload mismatch")
    require(set(files).issubset(seen), "missing payload")


def main():
    path, arch, version, binary, sha = sys.argv[1:]
    abi = {"arm64": "aarch64", "amd64": "x86_64"}[arch]
    require(re.fullmatch(r"[0-9]+\.[0-9]+\.[0-9]+", version), "version")
    require(re.fullmatch(r"[a-f0-9]{40}([a-f0-9]{24})?", sha), "commit")
    require(Path(path).name == f"iptv-cleaner-termux_{version}_{abi}.deb", "asset name")
    fields = {"Package": "iptv-cleaner-termux", "Architecture": abi,
              "Version": version, "X-Source-Commit": sha, "Conflicts": "iptv-cleaner",
              "Depends": "ffmpeg, sqlite, ca-certificates, termux-services, coreutils, bash"}
    for key, expected in fields.items():
        value = subprocess.check_output(["dpkg-deb", "-f", path, key], text=True)
        require(value.strip() == expected, key)
    root = "data/data/com.termux/files/usr/"
    src = Path(__file__).parent
    controls = {s: (0o755, src / s) for s in ("preinst", "postinst", "prerm", "postrm")}
    controls["control"] = (0o644, None)
    files = {"bin/iptv-cleaner": (0o700, Path(binary)),
             "share/iptv-cleaner/config.default.json": (0o600, src / "config.default.json")}
    for script in ("run", "log/run"):
        files["libexec/iptv-cleaner/service/" + script] = (0o700, src / "service" / script)
    verify_tar(subprocess.check_output(["dpkg-deb", "--ctrl-tarfile", path]), controls, True)
    verify_tar(subprocess.check_output(["dpkg-deb", "--fsys-tarfile", path]),
               {root + k: v for k, v in files.items()})
    subprocess.run(["go", "run", "./packaging/android/verify", binary, arch, sha], check=True)


if __name__ == "__main__":
    main()
