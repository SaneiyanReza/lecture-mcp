"""Build a dependency-free MCPB launcher + native MIT core binaries and registry metadata.

No uploads, registry authentication, model downloads, user configuration changes,
or third-party code/model redistribution.
"""
import argparse
import hashlib
import json
import os
import pathlib
import subprocess
import tempfile
import zipfile
from package_release import ROOT, TARGETS, DOCUMENTS

def write_file(z, source, name, executable=False):
    entry = zipfile.ZipInfo.from_file(source, name)
    entry.create_system = 3
    entry.external_attr = ((0o100755 if executable else 0o100644) << 16)
    z.writestr(entry, source.read_bytes(), compress_type=zipfile.ZIP_DEFLATED)

def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--out", required=True)
    parser.add_argument("--go", default="go")
    parser.add_argument("--version", default="0.2.0-beta.1")
    args = parser.parse_args()
    version = args.version
    if not version or len(version)>40 or any(c not in "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789.-" for c in version):
        parser.error("invalid release version")
    out = pathlib.Path(args.out).resolve()
    out.mkdir(parents=True, exist_ok=True)
    bundle = out / f"lecture-mcp-{version}.mcpb"
    metadata = out / "server.json"
    if bundle.exists() or metadata.exists():
        raise FileExistsError("refusing to overwrite an existing bundle or metadata")
    manifest = json.loads((ROOT / "packaging/mcpb/manifest.json").read_text(encoding="utf-8"))
    manifest["version"] = version
    allowed = {"manifest.json", "server/launcher.cjs", *DOCUMENTS}
    with tempfile.TemporaryDirectory(prefix="lecture-mcpb-") as work:
        tempor = pathlib.Path(work)
        staged = tempor / bundle.name
        with zipfile.ZipFile(staged, "x", zipfile.ZIP_DEFLATED) as z:
            z.writestr("manifest.json", json.dumps(manifest, ensure_ascii=False, indent=2)+"\n")
            write_file(z, ROOT/"packaging/mcpb/launcher.cjs", "server/launcher.cjs")
            for target in TARGETS:
                osname, arch = target.split("/")
                name = f"lecture-mcp-{osname}-{arch}" + (".exe" if osname == "windows" else "")
                binary = tempor / name
                env = dict(os.environ, GOOS=osname, GOARCH=arch, CGO_ENABLED="0")
                subprocess.run([args.go, "build", "-trimpath", "-ldflags", f"-X main.version={version}", "-o", str(binary), "./cmd/lecture-mcp"], cwd=ROOT, env=env, check=True)
                write_file(z, binary, f"server/{name}", executable=True)
                allowed.add(f"server/{name}")
            for doc in DOCUMENTS:
                write_file(z, ROOT/doc, doc)
        with zipfile.ZipFile(staged) as z:
            assert set(z.namelist()) == allowed and z.testzip() is None
            assert not any(n.startswith("integrations/") or n.endswith((".wasm",".tzf",".onnx")) for n in z.namelist())
            for n in allowed:
                if n.startswith("server/lecture-mcp-"):
                    assert (z.getinfo(n).external_attr >> 16) & 0o111 == 0o111
        # The temp directory can live on another filesystem.
        with staged.open("rb") as src, bundle.open("xb") as dst:
            import shutil
            shutil.copyfileobj(src,dst)
    with bundle.open("rb") as f:
        digest = hashlib.file_digest(f, "sha256").hexdigest()
    server = {
        "$schema": "https://static.modelcontextprotocol.io/schemas/2025-12-11/server.schema.json",
        "name": "io.github.SaneiyanReza/lecture-mcp",
        "description": "Extract authorized lecture evidence for AI-powered study notes and media export.",
        "title": "LectureMCP",
        "repository": {"url":"https://github.com/SaneiyanReza/lecture-mcp","source":"github","id":"1515692457"},
        "version": version,
        "packages": [{
            "registryType":"mcpb",
            "identifier":f"https://github.com/SaneiyanReza/lecture-mcp/releases/download/v{version}/{bundle.name}",
            "fileSha256":digest,
            "transport":{"type":"stdio"}
        }]
    }
    with metadata.open("x", encoding="utf-8", newline="\n") as f:
        json.dump(server, f, indent=2)
        f.write("\n")
    print(f"{bundle.name} {bundle.stat().st_size} bytes SHA256={digest}")
    print("Registry metadata generated locally. Do not publish until the exact release asset is public and validated.")

if __name__ == "__main__":
    main()
