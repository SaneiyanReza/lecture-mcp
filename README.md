# LectureMCP

**Turn recorded lectures into exam-ready notes with your AI agent.**

LectureMCP is an open-source, local-first toolkit and Model Context Protocol (MCP) server for authorized Adobe Connect recordings. Give your agent a recording link or ZIP, and ask for study notes, solved exercises, presentation material, or audio/video exports.

[Download v0.2.0-beta.1](https://github.com/SaneiyanReza/lecture-mcp/releases/tag/v0.2.0-beta.1) | [Quickstart](docs/QUICKSTART.md) | [راهنمای فارسی](docs/README.fa.md) | [Troubleshooting](docs/TROUBLESHOOTING.md)

> **Early public beta:** Adobe Connect is the supported recording provider. The end-to-end note workflow has been tested with Codex CLI on Windows. Cursor and Claude configuration templates are available, but full native-agent workflows have not been independently validated. Always review exam-critical details against the source.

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

Select the portable ZIP for your operating system from [Releases](https://github.com/SaneiyanReza/lecture-mcp/releases/tag/v0.2.0-beta.1).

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
| Persian study notes (TinyASR) | FFmpeg, existing compatible Node.js, an MCP-compatible AI client |
| Multilingual notes (Whisper) | FFmpeg, uv or an existing Python environment with faster-whisper, a Whisper model, an MCP-compatible AI client |

`pdftotext` is optional for PDF text. The core does not bundle FFmpeg, Node.js, Python, or model weights. Node.js 24 was tested for the TinyASR WASM runner. Run `lecture-mcp doctor` to check prerequisites without downloading anything; presence checks do not prove model or GPU functionality.

### 2. Connect your AI client

**Persian speech (optional one-time TinyASR setup):** in Windows PowerShell, use your own private data directory:

```powershell
.\lecture-mcp.exe setup tinyasr --language fa --client codex --data-dir 'D:\MyStudyData'
.\lecture-mcp.exe setup tinyasr --language fa --client codex --data-dir 'D:\MyStudyData' --yes
```

The first command only shows the plan. Run the second after reviewing the destination and license. Setup downloads pinned, hash-verified public runtime/model assets and the separate runner source, runs a local self-test, and prints your MCP configuration. It does not install system packages or change client settings. Set `--node` or `--ffmpeg` to an existing absolute executable path if needed.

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
| Spoken language is Persian (`fa` / `fa-IR`), with a configured external runner (TinyASR setup) | TinyASR (reported as `external`) |
| Persian, without a configured external runner | faster-whisper |
| Any other spoken language, or language unknown (`auto`) | faster-whisper |
| Explicit Whisper engine or a requested Whisper model | faster-whisper |
| Explicit external engine | Configured external runner; fails if not configured |
| MP3, WAV or MP4 only | No ASR |

Under the default `auto` engine policy, the host passes the **spoken language** (not the requested output language) to LectureMCP. For a known Persian lecture it should pass `language=fa`. If the language is unknown, Whisper can detect it during transcription. LectureMCP does not benchmark two models on the fly, automatically switch across them after language detection, or require both to be installed. An English lecture can be transcribed by Whisper and summarized in Persian by the AI client.

A custom external runner may be something other than TinyASR; the TinyASR setup binds the external engine to TinyASR. Do not combine an explicit external-engine request with a Whisper `model` parameter: they conflict.

TinyASR is a separate, local Persian option using [Telegram's TinyASR model](https://huggingface.co/TelegramMessenger/TinyASR) and [TinyASR upstream](https://github.com/dkaraush/tinyasr). The generated configuration is ASR-offline by default; optional Whisper downloads require `--allow-whisper-downloads` at setup, or configure a local Whisper environment/model. This is not a hidden fallback: failure of the selected runner is reported, not silently replaced by another engine.

Inspect `transcript_engine` in the lecture status/manifest (`external` or `whisper`). Completed evidence is cached and reused; explicitly requesting a different engine prompts re-transcription rather than falsely labeling cached text. A failed replacement retains the previous successful evidence. Advanced operators can choose `--asr-engine whisper` or `--asr-engine external` and supply approved local runner paths. See [TinyASR setup and offline options](docs/TINYASR_SETUP.md) and [external ASR protocol](docs/ASR_RUNNER_PROTOCOL.md).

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
