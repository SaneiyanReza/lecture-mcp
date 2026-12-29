# Quickstart: first recording

Choose media extraction or study material. LectureMCP runs locally; only the AI client writes final notes or a presentation. See the [README](../README.md) for the engine selection table.

## 1. Get the portable binary

Download the appropriate ZIP from [v0.3.0-beta.1 Releases](https://github.com/SaneiyanReza/lecture-mcp/releases/tag/v0.3.0-beta.1): Windows x64, Linux x64/ARM64, or macOS Intel/Apple Silicon. Check its SHA-256 against SHA256SUMS.txt via `Get-FileHash <zip>` on Windows, `sha256sum <zip>` on Linux or `shasum -a 256 <zip>` on macOS. Extract it and open a terminal in the directory. No Go, clone or build is required.

For source development only: Go 1.24.4+, then `go build -o lecture-mcp ./cmd/lecture-mcp` (use `.exe` on Windows).

## 2. Choose your workflow and dependencies

- **Media only:** FFmpeg; FFprobe for original-screen MP4. Skip ASR and the MCP host if using the CLI.
- **Notes with multilingual TinyASR:** FFmpeg, existing compatible Node.js (Node 24 tested), the selected language packs, and a compatible AI host. Python/uv are not required for TinyASR itself.
- **Optional alternative:** FFmpeg, Whisper via uv or existing Python/faster-whisper, and a compatible AI host.

Use existing trusted absolute paths instead of changing PATH. `pdftotext` is optional. `lecture-mcp doctor` checks presence offline, not runtime/GPU/model accuracy. It may show optional tools as missing. For Whisper GPU acceleration, see the [faster-whisper GPU requirements](https://github.com/SYSTRAN/faster-whisper#gpu); a driver alone is not sufficient.

## 3. Generate the correct MCP configuration

### Multilingual TinyASR (recommended)

Install only the speech languages you need. The example installs Persian and English; repeat setup for other languages when needed. The generated profile automatically selects an installed pack for known speech or uses local TinyLID for unknown speech. If confidence is low or a pack is absent it reports the issue. No inference-time downloads. For the legacy Persian-only setup, see the dedicated setup guide.

Windows PowerShell:

```powershell
.\lecture-mcp.exe setup tinyasr --multilingual --language fa,en --client codex --data-dir 'D:\MyStudyData'
.\lecture-mcp.exe setup tinyasr --multilingual --language fa,en --client codex --data-dir 'D:\MyStudyData' --yes
```

On Linux/macOS use `./lecture-mcp` and an absolute private data directory. The plan makes no writes; `--yes` authorizes pinned, hash-verified public asset downloads and writes to the chosen directory. It checks existing Node, verifies the runner/model, runs a local silence self-test and prints the MCP entry. This does not mutate system or client settings. If dependencies are not on PATH, pass their absolute existing paths using `--node` and `--ffmpeg`. See [online/offline TinyASR setup](TINYASR_SETUP.md).

### Whisper option

Skip TinyASR setup and generate the MCP entry:

```powershell
.\lecture-mcp.exe config --client codex --data-dir 'D:\MyStudyData'
```

Using uv, the standalone configuration may download dependencies and model on first use; set `--asr-offline` if you do not want that. Use `--whisper-python <absolute-existing-python> --model <absolute-verified-model-dir> --asr-offline` to use an existing local faster-whisper environment/model without uv provisioning. Use `--ffmpeg` and `--uv` for absolute executable paths as needed.

For a TinyASR configuration, Whisper downloads are disabled by default; optionally pass `--allow-whisper-downloads` to TinyASR setup if you explicitly wish to allow them, or set existing `--whisper-python` and `--model` in that setup. Keep the printed TinyASR entry (plain `config` alone will not preserve the runner).

### Connect the host

Replace `codex` with `cursor` or `claude` in the command. Merge only the generated LectureMCP entry into the host configuration; Cursor/Claude use JSON `mcpServers`, Codex uses TOML `[mcp_servers.lecture-mcp]`. Reload MCP or restart the host as needed. Confirm the connection and approve the intended operations in the host's supported permission UI. The host may require its own model access; LectureMCP does not provide unlimited model usage or an extra LLM API key.

For hosts supporting MCPB, see [Bundle/Registry](MCP_REGISTRY.md). A successful stdio connection alone does not establish full native-agent workflow compatibility; real one-request notes have been verified with Windows Codex CLI. Cursor and Claude templates are for evaluation.

## 4. Ask for the output

Use a valid authorized Adobe Connect URL or local ZIP:

> This recording is taught in Persian. Use LectureMCP to write concise Persian exam notes, with instructor emphasis, worked examples, assigned exercises and timestamped board/slide evidence: <recording>.

For an English lecture with Persian notes, say the spoken language is English. When the language is unknown, `language=auto` uses local TinyLID with the multilingual profile, then a verified installed pack. Without that profile, the configured legacy engine or Whisper policy applies. The selected engine and TinyASR language/pack provenance are shown in status. See the [engine selection table](../README.md#how-speech-to-text-engine-selection-works).

Other tasks:

> Create a ten-minute presentation outline and speaker notes from this recording.

> Extract only the MP3 from this recording.

The host should start preparation, obtain the returned lecture ID internally, poll status and read chronological content windows and relevant images/slides. For media-only requests it should skip ASR, start export and poll until complete. Missing or partial evidence must be explicitly disclosed. Extra explanations and extended practice should remain separate from instructor content.

## 5. CLI use without an AI host

Media:

```sh
lecture-mcp prepare --input recording.zip --skip-transcript
lecture-mcp export --id <returned-id> --format mp3
lecture-mcp export --id <returned-id> --format mp4 --video-mode auto
```

Local evidence (not final notes), with the standard Whisper path:

```sh
lecture-mcp prepare --input recording.zip --language fa --title "Session 01"
lecture-mcp inspect --id <returned-id>
lecture-mcp content --id <returned-id> --start-ms 0 --window-ms 300000
lecture-mcp prompt
```

Add `--data-dir` consistently to choose the private directory for all commands. See `lecture-mcp help` for options. Use an authorized HTTPS URL in place of ZIP only if archive download is permitted. Local cache keys use file hashes; remote keys exclude transient query tokens. Use `--force-refresh` only for intentional reprocessing. If permission expires or the source blocks network access, use an authorized ZIP; do not bypass restrictions.

## 6. Check the result

Compare important instructor statements with the timestamps and available evidence. Separate AI-generated solutions and student comments from verified instructor statements. Missing slide bytes cannot be reconstructed, and a sampled video preview is not the original recording. Local ASR doesn't imply local final AI inference: the host may send requested evidence to its model provider. Use only material you are authorized to process. See [troubleshooting](TROUBLESHOOTING.md) and [security](../SECURITY.md).
