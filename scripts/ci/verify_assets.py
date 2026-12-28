"""Reject absent, unexpected or malformed release archives before publishing."""
import argparse
from pathlib import Path
import tarfile
import zipfile


def verify_assets(folder, version, include_images=True):
    stem = f"AuthDock-{version}"
    names = {
        f"{stem}-linux-{arch}.tar.gz" for arch in ("amd64", "arm64")
    } | {
        f"{stem}-windows-{arch}.zip" for arch in ("amd64", "arm64")
    } | {f"{stem}-web-dist.tar.gz"}
    if include_images:
        names |= {f"{stem}-docker-{arch}.tar.gz" for arch in ("amd64", "arm64")}
    actual = {p.name for p in folder.iterdir()}
    if names != actual:
        raise ValueError(f"Missing: {sorted(names - actual)}; unexpected: {sorted(actual - names)}")

    for arch in ("amd64", "arm64"):
        with tarfile.open(folder / f"{stem}-linux-{arch}.tar.gz", "r:gz") as archive:
            members = archive.getmembers()
            if (len(members) != 1 or members[0].name != "authdock"
                    or not members[0].isfile() or not members[0].size
                    or members[0].mode & 0o111 != 0o111):
                raise ValueError("Linux archive must contain only an executable authdock file")
        with zipfile.ZipFile(folder / f"{stem}-windows-{arch}.zip") as archive:
            if archive.namelist() != ["authdock.exe"] or not archive.getinfo("authdock.exe").file_size:
                raise ValueError("Windows archive must contain only authdock.exe")
        if include_images:
            with tarfile.open(folder / f"{stem}-docker-{arch}.tar.gz", "r:gz") as archive:
                if not archive.getmember("manifest.json").isfile():
                    raise ValueError("Docker image must be a docker-loadable archive")

    with tarfile.open(folder / f"{stem}-web-dist.tar.gz", "r:gz") as archive:
        entries = archive.getmembers()
        if not all(m.name == "web/dist" or m.name.startswith("web/dist/") for m in entries):
            raise ValueError("Web archive must be rooted at web/dist")
        if not archive.getmember("web/dist/index.html").isfile():
            raise ValueError("Missing web index.html")
        if not any(m.isfile() and m.name.startswith("web/dist/assets/") for m in entries):
            raise ValueError("Missing web assets")


if __name__ == "__main__":
    ap = argparse.ArgumentParser(description=__doc__)
    ap.add_argument("folder", type=Path)
    ap.add_argument("version")
    ap.add_argument("--without-images", action="store_true")
    args = ap.parse_args()
    verify_assets(args.folder, args.version, not args.without_images)
    print("Release asset layout verified")
