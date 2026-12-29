# LectureMCP

**Turn recorded lectures into exam-ready notes with your AI agent.**

LectureMCP is an open-source, local-first toolkit and Model Context Protocol (MCP) server for authorized Adobe Connect recordings. Give your agent a recording link or ZIP, and ask for study notes, solved exercises, presentation material, or audio/video exports.

[Download a release](https://github.com/SaneiyanReza/lecture-mcp/releases) | [Quickstart](docs/QUICKSTART.md) | [راهنمای فارسی](docs/README.fa.md) | [Troubleshooting](docs/TROUBLESHOOTING.md)

> **v0.3 development candidate:** the multilingual setup below requires the new binary; v0.2.0-beta.1 still supports the original Persian-only setup. **Early beta:** Adobe Connect is the supported recording provider. The end-to-end note workflow has been tested with Codex CLI on Windows. Cursor and Claude configuration templates are available, but full native-agent workflows have not been independently validated. Always review exam-critical details against the source.

## What can I do with it?

| Request | Output |
| --- | --- |
| Prepare me for an exam | Concise notes, instructor's exam points, examples, solved exercises, timestamps |
| Help me present this lecture | An outline, talking points, and speaker notes written by your AI agent |
| Extract audio | MP3 or WAV, without installing a speech model |
| Export video | MP4 with available original screen motion or a labeled evidence preview |
| Inspect the source | Time-aligned transcript, board snapshots, available slides and screen-share frames |

Unlike a conventional downloader, LectureMCP exposes the lecture's recoverable teaching evidence to your AI client, not just media files. It reports missing sources instead of reconstructing content that was never available.

## Get started in three steps

### 1. Download the executable

Select the portable ZIP for your operating system from [Releases](https://github.com/SaneiyanReza/lecture-mcp/releases).

| OS | Asset suffix |
| --- | --- |
| Windows x64 | `windows-amd64.zip` |
| Linux x64 / ARM64 | `linux-amd64.zip` / `linux-arm64.zip` |
| macOS Intel / Apple Silicon | `darwin-amd64.zip` / `darwin-arm64.zip` |

Verify the ZIP against `SHA256SUMS.txt`, extract it, and open a terminal in its directory. No source clone or Go installation is required.

Choose only what you need:

| Workflow | Prerequisites |
| --- | --- |
| Audio/video extraction | FFmpeg; FFprobe for original-screen MP4 |
| Study notes (multilingual TinyASR) | FFmpeg, existing compatible Node.js, an MCP-compatible AI client |
| Optional Whisper compatibility/alternative | FFmpeg, uv or an existing Python environment with faster-whisper, a Whisper model, an MCP-compatible AI client |

`pdftotext` is optional for PDF text. The core does not bundle FFmpeg, Node.js, Python, or model weights. Node.js 24 was tested for the TinyASR WASM runner. Run `lecture-mcp doctor` to check prerequisites without downloading anything; presence checks do not prove model or GPU functionality.

### 2. Connect your AI client

**Multilingual TinyASR (recommended candidate setup):** in Windows PowerShell, use your own private data directory:

```powershell
.\lecture-mcp.exe setup tinyasr --multilingual --language fa,en --client codex --data-dir 'D:\MyStudyData'
.\lecture-mcp.exe setup tinyasr --multilingual --language fa,en --client codex --data-dir 'D:\MyStudyData' --yes
```

The first command only shows the plan. Run the second after reviewing the destination and license. Setup downloads pinned, hash-verified public runtime and only the selected language packs (example: Persian and English), plus the separate runner source; it runs local self-tests and prints MCP configuration. Repeat with another supported language and the same data directory to add a pack without reinstalling the previous ones. For Persian only choose `--language fa`. No download starts during inference. It does not install system packages or change client settings. Set `--node` or `--ffmpeg` to an existing absolute executable path if needed.

**Whisper instead:** skip TinyASR setup and generate a configuration using the core executable:

```powershell
.\lecture-mcp.exe config --client codex --data-dir 'D:\MyStudyData'
```

In this standalone Whisper configuration, first use may download Python dependencies/model weights via uv. For offline use, add `--asr-offline --whisper-python <existing-python> --model <local-model-directory>` with trusted absolute paths. See [Quickstart](docs/QUICKSTART.md) for all platforms and configuration options.

Replace `codex` with `cursor` or `claude` as appropriate. On Linux/macOS, use `./lecture-mcp` and a private absolute data directory. Copy or merge the generated entry into your selected client's MCP settings; do not overwrite existing servers. Reload the client and confirm LectureMCP connects. If you have enabled TinyASR, use the configuration printed by its setup command rather than replacing it with a plain Whisper configuration.

An optional [MCP Bundle (MCPB) and Registry package](docs/MCP_REGISTRY.md) is available for hosts supporting the bundle format. It is not a hosted service or a promise of one-click install for every client.

### 3. Give your agent a task

Use an authorized recording link or your own local ZIP. For example:

> This class is taught in Persian. Use LectureMCP to make concise exam notes in Persian, with instructor exam points, board evidence, examples, solved exercises and timestamps: <recording link or ZIP path>.

Other requests:

- "Create a ten-minute presentation outline and speaker notes from this recording."
- "Extract only the MP3 from this recording."
- "Export an MP4 with original screen motion if available."

The agent handles the internal lecture ID, progress polling, and evidence retrieval. For media-only use, you can also use the CLI directly without an AI client.

## How speech-to-text engine selection works

Speech recognition (ASR) converts the lecture audio to timestamped text; the AI client writes the final notes. These are separate jobs.

| Request for a new transcription | Engine selected |
| --- | --- |
| Multilingual profile configured, known spoken language | TinyASR using the installed pack for that language |
| Multilingual profile configured, spoken language unknown (`auto`) | TinyLID + speech VAD, then TinyASR using the detected language's installed pack |
| Requested pack missing / conflicting or uncertain LID | Actionable error, no automatic downloads or fabricated text |
| Legacy Persian setup, known Persian | TinyASR Persian runner |
| No TinyASR profile, or explicit Whisper engine/model | faster-whisper (if configured/available) |
| MP3, WAV or MP4 only | No ASR |

The host supplies the **spoken language**, not the requested note language. If unknown, TinyLID examines bounded portions of voiced audio and refuses low-confidence or conflicting results. The model catalog maps available upstream language variants to independently downloadable packs. A single selected language is transcribed throughout; mixed speech remains a quality limitation. Only languages tested on known references should be advertised as quality-validated. An English lecture can be transcribed in English while the AI client writes Persian notes.

The local TinyASR profile prints an offline-by-default configuration. If the selected language pack is missing, repeat `setup tinyasr --multilingual --language <code>` with the same data directory, review the plan and opt in with `--yes`. A request to an AI agent must not trigger unapproved model downloads. Existing verified packs are reused. Whisper remains available as an explicit alternate engine and can be configured locally or via `--allow-whisper-downloads` at setup. A failed TinyASR run never silently substitutes Whisper.

Use `asr_engine=tinyasr` for an explicit multilingual TinyASR request and `asr_engine=whisper` for Whisper; `external` retains operator-configured generic runner compatibility. `transcript_engine=external` together with `transcript_provenance.variant=tinyasr-multilingual` identifies TinyASR in completed evidence, including model pack, spoken language, and LID confidence when detected. Cache replacement requires explicit consent when engine/profile or requested language differs. See [TinyASR setup](docs/TINYASR_SETUP.md), [multilingual runner](integrations/tinyasr-multilingual/README.md), and [external ASR protocol](docs/ASR_RUNNER_PROTOCOL.md).

## How it works

```text
Authorized Adobe Connect link / ZIP
  -> Local Go engine: archive extraction + timeline reconstruction
  -> FFmpeg audio + board, slides and screen-share evidence
  -> TinyASR / Whisper (only when speech text is requested)
  -> Cached manifest, timestamped transcript, evidence windows
  -> MCP stdio -> AI client -> notes / presentation
             \-> CLI or MCP -> optional MP3 / MP4 export
```

The Go core handles extraction and orchestration. It has no built-in LLM, hosted backend, database, or separate LLM API key. The user's AI host accesses requested evidence and writes the final material using its own model access, image capabilities, and context limits.

- **Evidence:** supports recoverable XML whiteboard text/strokes, available PDF/Office assets and PPTX/DOCX text, sampled screen frames, and mixed audio with optional speaker/role focus. Roles do not prove professor identity.
- **Reliability:** bounded content windows, asynchronous jobs with progress/cancellation, cache reuse, and explicit warnings for missing or incomplete evidence. Short screen changes can be missed by sampled frames.
- **Note quality:** separates instructor explanations, explicit exam emphasis, examples/assigned exercises and AI-generated solutions or supplemental explanations. Cite timestamps and flag uncertain or missing content. Presentations follow the requested audience and format.
- **Media:** original-motion MP4 requires available archived screen streams and FFprobe; auto mode can fall back to a labeled still-frame preview. It is not the exact original Adobe room or webcam layout.

## CLI (no AI client required for media)

```sh
lecture-mcp prepare --input recording.zip --skip-transcript
lecture-mcp export --id <returned-id> --format mp3
lecture-mcp export --id <returned-id> --format mp4 --video-mode auto
```

For notes, use your AI client. CLI-only users can prepare evidence, inspect results, read timestamped content windows, or resume transcription via `prepare`, `inspect`, `content`, `transcribe` and `prompt`. Use the same `--data-dir` for each operation. See the [CLI and client guide](docs/QUICKSTART.md) and `lecture-mcp help`.

## Privacy and limitations

- Process only recordings you are authorized to download. Use a valid HTTPS archive link; if login, permission, expiry or network restrictions prevent access, obtain an authorized ZIP. No sign-in bypass or cross-host redirects.
- Recordings, transcripts and generated media remain in your local private data directory; choose its location with `--data-dir`. Disk usage can be substantial. Remote AI hosts may send requested evidence to their model provider, and their terms and usage limits apply.
- No model guarantees perfect speech recognition, especially for overlapping voices and technical terminology. Verify exam-critical details and distinguish AI answers from instructor statements.
- Other meeting providers are not supported yet. Screen, slide and audio availability depends on the archive.

[Security policy](SECURITY.md) | [Verification matrix](docs/TEST_MATRIX.md) | [Architecture](docs/ARCHITECTURE.md)

## Development and contributions

Go 1.24.4+ is required only for source builds. Clone the repository and run:

```sh
go test ./...
go vet ./...
go build -o lecture-mcp ./cmd/lecture-mcp
```

On Windows use an `.exe` suffix. See [CONTRIBUTING.md](CONTRIBUTING.md) and [release checklist](docs/RELEASE_CHECKLIST.md). Report bugs using synthetic inputs or sanitized diagnostics, not classroom recordings, transcripts, personal paths, or session tokens.

## License and credits

The original Go core is [MIT](LICENSE). The optional independent [TinyASR runner](integrations/tinyasr/README.md) is GPL-3.0-or-later; its pinned upstream assets have separate licenses and are not bundled in the portable MIT core. The project is independent and is not affiliated with Telegram or Adobe. See [THIRD_PARTY.md](THIRD_PARTY.md).
