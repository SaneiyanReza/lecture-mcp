# LectureMCP

Turn recorded lectures into exam-ready notes with an MCP-compatible AI agent.

Local-first Go CLI and Model Context Protocol (MCP) server that extracts time-aligned evidence from an authorized Adobe Connect recording. The user's AI agent writes the final study notes, not the extraction engine.

> Development MVP. Adobe Connect versions and archive formats vary. Always verify generated notes against the source lecture. Support for other providers is planned, not implemented.

## Features

- Import Adobe Connect recording ZIP or authorized HTTPS archive download link.
- Reconstruct cameraVoip/voip audio on the recording timeline using FFmpeg.
- Recover supported XML whiteboard text, lines, rectangles and pen strokes as SVG and PNG snapshots. PNG contains strokes; typed text is available separately and in SVG.
- List original PDF/Office assets and extract PPTX/DOCX text; PDF text requires optional pdftotext. Shared-document references are identified when source bytes are absent; decodable screen-share media yields time-stamped keyframes; arbitrary slide annotations in absent source media are not reconstructed.
- Optional local Persian or multilingual speech recognition using faster-whisper.
- Timestamped JSON content windows, whiteboard images and exam-note instructions over MCP stdio.
- CLI works independently of the IDE; the AI client is needed to compose notes.

## Prerequisites

- Go 1.24+ to build from source.
- FFmpeg on PATH, or pass its executable path using the ffmpeg flag. ffprobe is needed for original screen-motion export (normally distributed with FFmpeg).
- uv for Python 3.12 and faster-whisper; first transcription downloads Python, dependencies and the selected open model. Internet is required initially. Audio itself is transcribed locally.
- An MCP-compatible host, such as Cursor or Claude Code, for note generation.

## Install from source

    git clone https://github.com/SaneiyanReza/lecture-mcp.git
    cd lecture-mcp
    go build -o lecture-mcp ./cmd/lecture-mcp

On Windows use an .exe suffix. No database or hosted backend is needed. The GitHub repository is private during MVP validation.

## Check setup

    lecture-mcp doctor --ffmpeg ffmpeg --uv uv --model small

This command checks the local prerequisites without making network requests. GPU acceleration is chosen automatically when compatible CUDA libraries are available; otherwise CPU int8 is used. See the [faster-whisper GPU requirements](https://github.com/SYSTRAN/faster-whisper#gpu) for CUDA 12 and cuDNN 9 setup. Set LECTURE_MCP_WHISPER_DEVICE=cpu or cuda explicitly if needed. The GPU driver alone is not proof that the required runtime is installed. For difficult Persian speech, test --model turbo or large-v3 if you have enough RAM/disk; a larger model may be slower and can still misrecognize names or technical terms. Review transcript evidence against boards/slides. For a first-time model download through a SOCKS proxy, the adapter adds its required optional dependency; use an authorized network or a verified offline model if the registry is unreachable.

## CLI quick start

    lecture-mcp prepare --input "/path/to/recording.zip" --title "Computer Architecture - 05" --language fa
    lecture-mcp inspect --id <lecture-id>
    lecture-mcp content --id <lecture-id> --start-ms 0 --window-ms 300000
    lecture-mcp prompt

For an authorized link, pass its URL instead of ZIP path. Prefer ZIP if login cookies are required, a session expires, or raw-archive download is not permitted. The tool does not log in, bypass restrictions, reuse browser credentials or process a recording without authorized access. See [Adobe documentation](https://helpx.adobe.com/adobe-connect/kb/troubleshoot-recording-issues.html). Only HTTPS is supported; redirects to a different host are rejected.

To extract without transcription first, add --skip-transcript. Resume later:

    lecture-mcp transcribe --id <lecture-id> --language fa --model small

For offline use with a verified, previously downloaded faster-whisper model, pass an absolute local directory as --model. Install dependencies once before disconnecting. Use --data-dir to choose a private location outside the source checkout. Default: OS user cache / lecture-mcp. The engine saves raw assets, lecture.wav, transcript.json, whiteboard snapshots and manifest.json. Audio/ZIP data can consume substantial disk space. Delete only the generated lecture directory when no longer needed.

### Optional speaker focus

Recorded rooms may contain several simultaneous microphones. Default transcription uses all audio. The manifest lists anonymous numeric publisher IDs and recognized room roles (when available); these do not prove a speaker is the instructor. For an existing recording, use:

    lecture-mcp transcribe --id <lecture-id> --language fa --audio-focus hosts

Other modes: presenters (hosts and presenters), speaker:<numeric ID>, all. The original mixed audio stays intact. A missing matching publisher produces an explicit error, not a silent fallback. MCP accepts audio_focus in prepare_lecture and transcribe_lecture; use force=true when replacing an existing transcript. Focused transcripts omit other participants and must be labeled accordingly.

### Export audio without ASR

    lecture-mcp prepare --input recording.zip --skip-transcript
    lecture-mcp export --id <lecture-id> --format mp3

Use wav to return the original reconstructed WAV. MP3 encoding requires FFmpeg with libmp3lame. No speech recognition/model download is needed. The MCP host can call export_audio after prepare_lecture with skip_transcript=true. Output is stored privately in the lecture directory; exact original recording layout or professor identity is not inferred.

### Export MP4 with original motion when available

    lecture-mcp export --id <lecture-id> --format mp4
    lecture-mcp export --id <lecture-id> --format mp4 --video-mode screen
    lecture-mcp export --id <lecture-id> --format mp4 --video-mode preview

The MCP host calls export_video with optional mode=auto/screen/preview. Auto prefers decodable original archived screen-share FLV streams, reconstructing the lecture timeline with actual moving images, black gaps and available audio. Frames are normalized to 1280x720 at 15 fps; where timed shares overlap the latest start wins. It is not the original Adobe room layout, webcam composite or exact source frame rate. Unknown timing is disclosed; multiple untimed streams are not guessed. If source motion is unavailable, auto falls back to a clearly labeled sampled board/screen evidence preview. Explicit preview mode (or export_video_preview) creates still-frame reconstruction. If no visual evidence exists, use audio or supply an authorized screen recording. A supplied local video currently contributes sampled frames; original-motion export reads archived FLV sources. Video export can take time and requires H.264/AAC support. Board typed text in SVG depends on SVG/font rendering support.

### Optional offline external ASR engine

LectureMCP can use an independently configured executable that implements the [external ASR file protocol](docs/ASR_RUNNER_PROTOCOL.md). This is an optional engine integration, not a bundled model or an additional API service.

    lecture-mcp doctor --asr-runner /absolute/path/to/runner --asr-model /absolute/path/to/model --language fa
    lecture-mcp prepare --input recording.zip --language fa --asr-engine auto --asr-runner /absolute/path/to/runner --asr-model /absolute/path/to/model
    lecture-mcp serve --asr-runner /absolute/path/to/runner --asr-model /absolute/path/to/model

With an operator-configured runner, auto selects the external engine for explicitly Persian speech (fa/fa-IR). Otherwise it selects Whisper. To request Whisper explicitly use --asr-engine whisper, or specify a Whisper --model. To request the external runner explicitly use --asr-engine external. A failed external run is reported; it does not silently substitute another model. To replace a cached transcript under another engine, request transcribe_lecture(force=true, asr_engine=...) or the CLI transcribe command. Existing successful evidence is preserved if replacement fails.

TinyASR is a candidate external runner with promising Persian accuracy and speed in local evaluation, but its code/weights are GPL-3.0-or-later. LectureMCP does not link, vendor, download, or distribute TinyASR, its models, or its native runtime. The optional executable must be separately obtained and configured by the operator. Distribution and licensing review is necessary before publishing any combined packages. Native Linux feasibility has been tested; native Windows/macOS packaging and release are not confirmed.

## Set up MCP

Cursor: add the following structure to the user or project MCP configuration, using your own executable and private data paths. Do not commit credentials or personal data paths.

    {
      "mcpServers": {
        "lecture-mcp": {
          "command": "/absolute/path/to/lecture-mcp",
          "args": ["serve", "--data-dir", "/private/lecture-data"]
        }
      }
    }

Windows paths need escaped backslashes in JSON. If FFmpeg is not on PATH, append --ffmpeg and the full executable path to args.

Codex (project or user configuration TOML, use your own paths):

    [mcp_servers.lecture-mcp]
    command = "/absolute/path/to/lecture-mcp"
    args = ["serve", "--data-dir", "/private/lecture-data"]

Claude Code:

    claude mcp add lecture-mcp -- /absolute/path/to/lecture-mcp serve --data-dir /private/lecture-data

In the agent, ask:

> Prepare my authorized lecture ZIP, poll its status, read the exam-note template, retrieve every time window and relevant whiteboard image, then create Persian exam-ready notes in Courses/Computer-Architecture/Session-05/Notes.md. Do not invent professor statements; distinguish AI-generated solutions and cite timestamps.

One-link workflow: give your Agent an authorized lecture URL or ZIP and ask for an exam-ready notebook. The MCP server instructions guide the Agent through prepare, status polling, transcription, assets and the exam template. Cached recordings are reused by a fingerprint of the host and recording path (session tokens are excluded, never stored). Local ZIPs use a content hash. Use force_refresh (CLI --force-refresh) only when underlying content changed or you explicitly want to reprocess.

While an ASR job is running, get_status includes its stage/progress and get_lecture_content can expose partial transcript checkpoints. A partial notebook must be clearly marked incomplete until all available evidence is processed.

### MCP tools

| Tool | Purpose |
| --- | --- |
| prepare_lecture | Starts one asynchronous local extraction job. |
| get_status | Polls job; partial indicates missing transcript, not successful full analysis. |
| export_video | Auto original screen motion when available, otherwise labeled evidence preview; explicit modes. |
| export_video_preview | Local sampled-evidence MP4 reconstruction, with explicit limitations. |
| export_audio | Export private local MP3 or WAV without ASR. |
| transcribe_lecture | Resumes ASR of existing extracted lecture audio by ID without redownloading. |
| get_lecture_content | Retrieves bounded chronological content windows, following next_ms. |
| get_whiteboard | Returns a reconstructed board PNG and typed text. |
| get_visual | Reads timestamped screen share frame for vision-capable agents. |
| get_slide | Reads slide metadata and extracted text (when available). |
| get_exam_note_template | Returns a consistent note-writing and provenance standard. |

When a lecture is partial because transcription was skipped, call transcribe_lecture with its ID, poll get_status, then retrieve the complete evidence. Configure the local server with serve --model /absolute/path/to/verified/model to reuse an offline model. Do not start duplicate jobs; the transcription lock protects focus and checkpoint updates across processes. A failed replacement retains the previous successful manifest and result. If a process crashes and leaves a .transcribing lock, verify no transcription is running before removing that lock. Restarted ASR starts from the existing audio rather than redownloading or falsely treating a partial transcript as complete. The AI host receives requested transcript/board evidence. That host's model usage, image support, data handling and context limits apply. The MCP engine does not require an additional LLM API key and does not itself generate a final note. The AI host may send evidence to its model provider.

## Output standard

Professor explanation; board and slides; explicitly stated exam emphasis; professor examples with worked solutions; assigned exercises with verified answers; separate AI supplemental explanations; quick exam review. Number sections and cite timestamps. Flag missing evidence instead of inventing it.

### Screen share

The tool detects archived screen-share stream events and extracts sampled PNG frames (scene changes and periodic samples). If the archive lacks decodable screen media, you can supply an authorized local MP4 or other supported video export:

    lecture-mcp prepare --input recording.zip --screen-video screen-recording.mp4 --screen-start-ms 0

The MCP prepare tool accepts equivalent screen_video and screen_start_ms parameters. Use the actual recording timeline offset, not a guessed alignment. Frames are sampled evidence; short changes may be missed. Vision-capable AI clients can retrieve them via get_visual. If the visual source is absent or not decodable, warnings state the gap rather than hallucinating screen material.

## Architecture

    Adobe Connect ZIP / HTTPS
      -> safe archive extraction
      -> timeline + whiteboard + local ASR
      -> manifest / bounded windows
      -> CLI + MCP stdio
      -> user's AI client -> exam notes

The normalized manifest is independent of the host. A future adapter may implement Zoom, Teams, BigBlueButton or local media; those integrations are not currently supported.

## Development

    go test ./...
    go vet ./...
    go build -o bin/lecture-mcp ./cmd/lecture-mcp
    python scripts/smoke_mcp.py --binary bin/lecture-mcp

Tests use synthetic data only. Private class archives, session links, transcripts and generated notes must never enter source control. For local fixture testing, pass an authorized ZIP to the smoke script with --fixture and optionally --ffmpeg.

## License

MIT for original LectureMCP code. Dependencies and external tools have their own licenses. FFmpeg and model weights are not embedded or relicensed by this project. See THIRD_PARTY.md and SECURITY.md.
[راهنمای فارسی](docs/README.fa.md)
