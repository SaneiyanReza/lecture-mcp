# Optional TinyASR integration

This standalone, source-only Node.js runner (GPL-3.0-or-later; see [LICENSE](LICENSE)) implements LectureMCP's generic local ASR file protocol for TinyASR's WebAssembly API v10. The MIT Go core does not link to, embed, or redistribute the runtime, model weights, or this runner in its portable core archives. No npm dependencies are required. The initial automatic setup targets Persian (fa).

## Quick setup (v0.2.0-beta.1+)

Prerequisites: the LectureMCP executable, existing Node.js with WebAssembly relaxed SIMD support (Node 24 was tested), FFmpeg for archive audio extraction, and an authorized recording. First review the plan (no filesystem writes or network):

```sh
lecture-mcp setup tinyasr --language fa --data-dir /absolute/private/study-data --client codex
```

Repeat with `--yes` after reviewing the directory and licenses. The explicit setup retrieves a separately licensed runner source and its license, pinned upstream WASM and compressed Persian model/VAD, verifies exact sizes and SHA-256, expands the model, and runs an offline silence self-test. A verified installation is reused; an invalid existing installation is never overwritten. The command prints only the selected host's MCP entry to stdout, and progress on stderr; merge the entry yourself. No client/global setting, PATH, Python or Node installation is changed. The default generated config disables automatic Whisper downloads; allow them explicitly with `--allow-whisper-downloads` if desired, or provide an existing `--whisper-python` and local Whisper `--model`.

Windows example (PowerShell):

```powershell
.\lecture-mcp.exe setup tinyasr --language fa --data-dir 'D:\MyStudyData' --client codex --yes
```

Use `--client cursor` or `--client claude` for JSON config. Provide `--node` with an existing absolute Node path if Node is not on PATH. The default engine directory is the data directory's `engines/tinyasr-fa-v10` subdirectory. You can override with `--install-dir` pointing to an absolute, dedicated directory.

From a source checkout, explicitly use `--runner-dir ./integrations/tinyasr` if not run from the checkout root. The portable core uses a pinned version of the separately licensed runner source at the matching release tag. The tag must exist before automatic runner retrieval from a standalone binary can work; source checkout or offline assets work without it.

### Air-gapped setup

Download or copy the exact verified upstream assets using a trusted connection and the pinned links below. The local assets directory may contain either the original compressed `fa.tzf.gz` and `silero_vad.onnx.gz`, or corresponding uncompressed `fa.tzf` and `silero_vad.onnx`, plus `tinyasr.wasm` (the relaxed SIMD module renamed locally). Keep the runner source and GPL license in a separate directory.

```sh
lecture-mcp setup tinyasr --language fa --client codex --data-dir /private/study-data --offline --yes --assets-dir /path/to/verified-model --runner-dir /path/to/integrations/tinyasr
```

The offline flag never requests network access. A missing file, altered hash, or runtime incompatibility produces an actionable error. If setup is interrupted, its final directory is not published until validation succeeds. An orphaned `.setup-lock` can be removed only after confirming no setup process is active. For a corrupt old installation choose another `--install-dir`, rather than having the tool delete existing user files.

### Attribution and pinned inputs

- [TinyASR upstream source, pinned revision](https://github.com/dkaraush/tinyasr/tree/39021c5372df3d311c9968583c60331e03ab097b)
- [Official Persian model/VAD repository, pinned revision](https://huggingface.co/TelegramMessenger/TinyASR/tree/7a22af6ecb5b28aab96afb92be6b528b079a4d7d/models)
- [Official WASM, pinned revision](https://raw.githubusercontent.com/dkaraush/tinyasr/39021c5372df3d311c9968583c60331e03ab097b/web/tinyasr-relaxed.wasm)

The setup verifies the published assets against pinned SHA-256 values in `cmd/lecture-mcp/setup_tinyasr.go`. TinyASR and its model are separately licensed; Silero VAD has its own MIT licensing. Review upstream notices and the model card. This project is independent, not affiliated with Telegram. Distribution of any modified binaries or combined packages requires checking the applicable corresponding-source and license obligations; separate processes alone are not a legal conclusion.

### Runtime and limitations

For explicitly Persian spoken audio, auto engine selection uses the configured local runner; other spoken languages use Whisper by policy. Output language is not necessarily the lecture's spoken language. An unavailable configured engine produces an error, never a hidden fallback or fabricated transcript. For media-only requests no ASR engine is needed. The AI host writes the notes after reading the available evidence; it may use a remote LLM according to the host's data policy. ASR accuracy varies with speech, noise, overlap, and technical terminology. Verify exam points and exercise answers against the cited lecture evidence.

Run the standalone source tests with `node --test integrations/tinyasr/runner.test.cjs` from the checkout root.
