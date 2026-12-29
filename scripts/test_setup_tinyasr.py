"""Optional actual offline TinyASR setup acceptance; no private data or downloads.

Supply a verified local asset directory containing either uncompressed model files
or pinned gzip assets, and the official WASM under the local tinyasr.wasm name.
Run against a built executable after reviewing the separate GPL license.
"""
import argparse
import json
import pathlib
import subprocess
import tempfile
import tomllib

def run(binary, args, success=True):
    process = subprocess.run([binary, "setup", "tinyasr", *args], text=True,
                             capture_output=True, timeout=100)
    assert (process.returncode == 0) == success, process.stderr
    return process.stdout

def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--binary", required=True)
    parser.add_argument("--assets-dir", required=True)
    parser.add_argument("--runner-dir", default="integrations/tinyasr")
    args = parser.parse_args()
    binary = str(pathlib.Path(args.binary).resolve())
    assets = str(pathlib.Path(args.assets_dir).resolve())
    runner = str(pathlib.Path(args.runner_dir).resolve())
    with tempfile.TemporaryDirectory(prefix="lecture-setup-") as temp:
        data = pathlib.Path(temp) / "study path with spaces"
        base = ["--language", "fa", "--data-dir", str(data), "--offline",
                "--assets-dir", assets, "--runner-dir", runner]
        plan = json.loads(run(binary, base))
        assert plan["action"] == "plan_only" and not data.exists()
        run(binary, base + ["--yes", "--client", "wrong"], success=False)
        assert not data.exists()
        run(binary, base + ["--yes", "--language", "en"], success=False)
        assert not data.exists()
        run(binary, base + ["--yes", "--node", str(data / "missing-node")], success=False)
        assert not data.exists()
        cfg = json.loads(run(binary, base + ["--yes", "--client", "cursor"]))
        entry = cfg["mcpServers"]["lecture-mcp"]
        assert "--asr-offline" in entry["args"]
        engine = pathlib.Path(entry["args"][entry["args"].index("--asr-model") + 1])
        assert all((engine / n).is_file() for n in
                   ["tinyasr.wasm", "fa.tzf", "silero_vad.onnx", "runner.cjs", "LICENSE"])
        # Reuse the same verified installation without touching network or clients.
        config = tomllib.loads(run(binary, base + ["--yes", "--client", "codex"]))
        assert config["mcp_servers"]["lecture-mcp"] == entry
        claude = json.loads(run(binary, base + ["--yes", "--client", "claude",
                                               "--allow-whisper-downloads"]))
        assert "--asr-offline" not in claude["mcpServers"]["lecture-mcp"]["args"]
        # Tampering in disposable test data should be detected, never overwritten.
        (engine / "runner.cjs").write_text("tampered", encoding="utf-8")
        run(binary, base + ["--yes"], success=False)
        assert (engine / "runner.cjs").read_text(encoding="utf-8") == "tampered"
        print("PASS: plan, wrong client/language, missing Node, actual offline setup/self-test, "
              "path spaces, idempotent Cursor/Codex/Claude config, opt-in Whisper downloads, "
              "tampered existing install preserved")

if __name__ == "__main__":
    main()
