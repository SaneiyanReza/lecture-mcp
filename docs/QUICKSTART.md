# Quickstart: from one class recording to a usable result

LectureMCP is a local-first extraction engine and MCP server for authorized Adobe Connect archives. Intended users are students/researchers with a compatible AI host. It does not provide sign-in bypasses, unlimited model usage, or a built-in chat model.

## 1. Choose how you want to use it

- **Only download/export media, no AI host:** use the CLI (`prepare --skip-transcript`, then `export`). No ASR model or uv necessary.
- **Exam notes or presentation:** prepare an AI host and a local speech engine (Whisper with uv, or a separately configured external runner). The AI host composes the final material.

## 2. Get the executable

Download the appropriate Windows x64 or Linux x64 ZIP and SHA256SUMS.txt from [a compatible beta release](https://github.com/SaneiyanReza/lecture-mcp/releases). Check its SHA-256 (PowerShell: `Get-FileHash <zip>`; Linux: `sha256sum <zip>`) before extracting. For other platforms or development, build from the source checkout using Go 1.24.4+:

```sh
go build -o lecture-mcp ./cmd/lecture-mcp
```

Windows PowerShell:

```powershell
go build -o lecture-mcp.exe ./cmd/lecture-mcp
.\lecture-mcp.exe version
```

The first beta includes portable Windows x64 and Linux x64 core binaries and matching SHA-256 checksums. It does not embed FFmpeg, uv, model weights, or the independent GPL runner.

## 3. Check dependencies

Install FFmpeg/ffprobe and uv through their official distribution channels only if needed. Use trusted existing absolute paths instead of changing PATH:

```powershell
.\lecture-mcp.exe doctor --ffmpeg 'C:\Tools\ffmpeg\bin\ffmpeg.exe' --uv 'C:\Tools\uv.exe' --language fa
```

```sh
./lecture-mcp doctor --language fa
```

`doctor` is offline and checks presence, not working GPU/runtime libraries or the accuracy of models. `ffprobe` is needed for original-screen MP4; `pdftotext` is optional for PDF text. The standard Whisper setup downloads dependencies and model files on first use, then transcribes locally. Use a verified offline model directory and `--asr-offline` if internet access is limited. For no uv provisioning, add `--whisper-python` with an existing absolute Python executable that already imports faster-whisper. The flags, not ambient environment variables, enforce the chosen ASR download policy across MCP hosts. A named model may still be cached locally; use a verified absolute model to avoid ambiguity. For external runner setup, see [protocol](ASR_RUNNER_PROTOCOL.md). TinyASR is optional and separately licensed; a supported portable native runner for every platform has not yet been verified. Operators may also configure a separately obtained trusted interpreter script (`--asr-runner-script`, e.g. existing Node), but this is an experimental compatibility path rather than bundled support.

## 4. Optional Persian setup (v0.2.0-beta.1+)

For v0.2.0-beta.1 or later, run `lecture-mcp setup tinyasr --language fa --client codex --data-dir /private/study-data` to review the plan, then add `--yes` to execute. The command checks an existing Node.js executable, retrieves and verifies the optional independent engine and model, runs a local silence test, and prints the host configuration. It does not modify client settings or install system packages. See [online/offline setup and attribution](TINYASR_SETUP.md). This command is not in the earlier v0.1.0-beta.1.

## 5. Connect your AI host

Generate the configuration for your client, **without writing any client setting**:

```powershell
.\lecture-mcp.exe config --client cursor --data-dir 'D:\MyStudyData' --ffmpeg 'C:\Tools\ffmpeg\bin\ffmpeg.exe'
.\lecture-mcp.exe config --client codex --data-dir 'D:\MyStudyData'
.\lecture-mcp.exe config --client claude --data-dir 'D:\MyStudyData'
```

Unix-like example:

```sh
./lecture-mcp config --client codex --data-dir "$HOME/lecture-data"
```

Copy or merge only the `lecture-mcp` entry into the project's MCP configuration, keeping existing settings. Cursor and Claude JSON use the `mcpServers` container; Codex uses a TOML `[mcp_servers.lecture-mcp]` table. Use the host's supported configuration workflow for the version you have. Restart the host or reload MCP servers if required. When the client prompts for tool permission, review and approve the specific local LectureMCP operation. The tool does not silently grant itself permission. An interactive approval may prevent noninteractive script execution; use the supported client approval interface. In a Codex CLI version that advertises its official automatic approval reviewer option, a scoped test can use that reviewer (not bypass approval controls). Confirm that `lecture-mcp` appears connected before testing.

Client compatibility is a release gate: successful stdio connection alone does not establish one-request note generation. Codex CLI on Windows has passed a real one-request notebook test; Cursor and Claude templates are offered for evaluation, not a claim of verified native-agent compatibility. An account login or model entitlement may be required by the host; LectureMCP does not add a separate LLM API key.

## 6. Ask for the output

Use an actual authorized recording URL or a ZIP from your university. Do not send the session token to unrelated services. If your AI host sends prompts to a remote model, its data policy applies; consider a local host for private content.

Persian exam notes:

> این کلاس را کامل بررسی کن و مطابق جزوه امتحانی LectureMCP برای من جزوه فارسی، نکات استاد و تمرین‌های حل‌شده بنویس. فایل یا لینک مجاز: <recording>

Presentation:

> از همین کلاس برای ارائه ده‌دقیقه‌ای فارسی، طرح اسلاید و متن گفتاری آماده کن: <recording>

Audio only:

> فقط MP3 کلاس را استخراج کن: <recording>

The host should start preparation, obtain the returned lecture ID internally, poll status and retrieve all time windows plus the relevant images/slides. For media output only it should skip ASR, start export and poll until complete. A missing slide, noisy speech, or partial transcription must be clearly disclosed. The default exam notebook is concise and exam-first, using the amount of substantive instruction instead of total recording time as a guide. Explicit professor examples, assignments and exam emphasis are preserved; extra explanations and extended practice are opt-in.

## 7. CLI without an AI host

```sh
./lecture-mcp prepare --input recording.zip --skip-transcript
./lecture-mcp export --id <returned-id> --format mp3
./lecture-mcp export --id <returned-id> --format mp4 --video-mode auto
```

Notes evidence locally (not final prose):

```sh
./lecture-mcp prepare --input recording.zip --language fa --title 'Session 01'
./lecture-mcp inspect --id <returned-id>
./lecture-mcp content --id <returned-id> --start-ms 0 --window-ms 300000
./lecture-mcp prompt
```

For a direct authorized HTTPS link use `--input` in exactly the same way, quoting the whole URL. Local archive cache keys use file hashes; remote keys exclude transient query tokens. Use `--force-refresh` only for intentional reprocessing. Do not rely on an expired URL when an authorized ZIP is available.

## 8. Check the result

For exam notes, compare the instructor's explicit statements to cited timestamps, distinguish student questions from instructor statements, and label any AI explanation or exercise solution. For audio/video, a reconstruction from the archive may differ from the original meeting layout. If a slide reference is missing its bytes, do not infer the original slide. See [troubleshooting](TROUBLESHOOTING.md).
