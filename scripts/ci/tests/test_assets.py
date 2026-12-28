import io
from pathlib import Path
import sys
import tarfile
import tempfile
import unittest
import zipfile

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
from package import package, package_web
from verify_assets import verify_assets
from release_notes import compose


class AssetTests(unittest.TestCase):
    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory()
        self.addCleanup(self.tmp.cleanup)
        root = Path(self.tmp.name)
        self.out = root / "packages"
        self.binary = root / "built"
        self.binary.write_bytes(b"binary")
        self.binary.chmod(0o600)
        self.web = root / "web" / "dist"
        (self.web / "assets").mkdir(parents=True)
        (self.web / "index.html").write_text("<html></html>")
        (self.web / "assets" / "app.js").write_text("console.log(1)")
        self.version = "v1.2.3"
        self.stem = "AuthDock-" + self.version

    def build_assets(self):
        for arch in ("amd64", "arm64"):
            package(self.binary, self.out, f"{self.stem}-linux-{arch}", True)
            package(self.binary, self.out, f"{self.stem}-windows-{arch}", False)
        package_web(self.web, self.out, self.stem + "-web-dist")

    def test_separate_assets(self):
        self.build_assets()
        verify_assets(self.out, self.version, include_images=False)
        with tarfile.open(self.out / f"{self.stem}-linux-amd64.tar.gz") as archive:
            self.assertEqual(archive.getnames(), ["authdock"])
            self.assertEqual(archive.getmember("authdock").mode, 0o755)
        with zipfile.ZipFile(self.out / f"{self.stem}-windows-arm64.zip") as archive:
            self.assertEqual(archive.namelist(), ["authdock.exe"])
        with tarfile.open(self.out / f"{self.stem}-web-dist.tar.gz") as archive:
            self.assertIn("web/dist/index.html", archive.getnames())
            self.assertIn("web/dist/assets/app.js", archive.getnames())

    def test_missing_or_unexpected_release_asset(self):
        self.build_assets()
        with self.assertRaises(ValueError):
            verify_assets(self.out, self.version)
        (self.out / "unexpected.zip").touch()
        with self.assertRaises(ValueError):
            verify_assets(self.out, self.version, include_images=False)

    def test_reject_extra_binary_member(self):
        self.build_assets()
        with zipfile.ZipFile(self.out / f"{self.stem}-windows-amd64.zip", "a") as archive:
            archive.writestr("web/dist/index.html", "unexpected")
        with self.assertRaises(ValueError):
            verify_assets(self.out, self.version, include_images=False)

    def test_docker_archive_manifest_and_expected_names(self):
        self.build_assets()
        for arch in ("amd64", "arm64"):
            with tarfile.open(self.out / f"{self.stem}-docker-{arch}.tar.gz", "w:gz") as archive:
                manifest = b"[]"
                member = tarfile.TarInfo("manifest.json")
                member.size = len(manifest)
                archive.addfile(member, io.BytesIO(manifest))
        verify_assets(self.out, self.version)

    def test_missing_inputs(self):
        with self.assertRaises(ValueError):
            package(self.web / "missing", self.out, "missing", True)
        (self.web / "index.html").unlink()
        with self.assertRaises(ValueError):
            package_web(self.web, self.out, "missing")

    def test_release_note_composition(self):
        folder = Path(self.tmp.name) / "notes"
        folder.mkdir()
        (folder / "template.md").write_text("Install {{VERSION}}")
        (folder / "v1.2.3.md").write_text("Changes")
        self.assertEqual(compose(folder, self.version), "Changes\n\nInstall v1.2.3\n")
        with self.assertRaises(ValueError):
            compose(folder, "../bad")


if __name__ == "__main__":
    unittest.main()
