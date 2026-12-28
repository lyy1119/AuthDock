"""Package independent backend and web release assets (ProjectTemplates adaptation)."""
import argparse
from pathlib import Path
import shutil
import tarfile
import tempfile
import zipfile


def package(binary, dest, stem, linux):
    dest.mkdir(parents=True, exist_ok=True)
    if not binary.is_file() or not binary.stat().st_size:
        raise ValueError("Missing executable")
    with tempfile.TemporaryDirectory() as temp:
        exe = Path(temp) / ("authdock" if linux else "authdock.exe")
        shutil.copyfile(binary, exe)
        exe.chmod(0o755)
        out = dest / (stem + (".tar.gz" if linux else ".zip"))
        if linux:
            with tarfile.open(out, "w:gz", format=tarfile.USTAR_FORMAT) as archive:
                archive.add(exe, arcname=exe.name)
        else:
            with zipfile.ZipFile(out, "w", zipfile.ZIP_DEFLATED) as archive:
                archive.write(exe, exe.name)
        return out


def package_web(web, dest, stem):
    if not (web / "index.html").is_file() or not (web / "assets").is_dir():
        raise ValueError("Missing built frontend")
    if not any(p.is_file() for p in (web / "assets").rglob("*")):
        raise ValueError("Empty frontend assets")
    if web.is_symlink() or any(p.is_symlink() for p in web.rglob("*")):
        raise ValueError("Frontend symlinks are forbidden")
    dest.mkdir(parents=True, exist_ok=True)
    out = dest / (stem + ".tar.gz")
    with tarfile.open(out, "w:gz", format=tarfile.PAX_FORMAT) as archive:
        archive.add(web, arcname="web/dist")
    return out


if __name__ == "__main__":
    ap = argparse.ArgumentParser(description=__doc__)
    mode = ap.add_mutually_exclusive_group(required=True)
    mode.add_argument("--binary", type=Path)
    mode.add_argument("--web", type=Path)
    ap.add_argument("--dest", default=Path("packages"), type=Path)
    ap.add_argument("--stem", required=True)
    ap.add_argument("--os", choices=["linux", "windows"])
    a = ap.parse_args()
    if a.binary is not None:
        if not a.os:
            ap.error("--binary requires --os")
        print(package(a.binary, a.dest, a.stem, a.os == "linux"))
    else:
        if a.os:
            ap.error("--web must not specify --os")
        print(package_web(a.web, a.dest, a.stem))
