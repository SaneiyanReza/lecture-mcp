# Troubleshooting

| Symptom | Action |
|---|---|
| HTTP 401/403 or login page | Obtain a fresh authorized recording link or download the ZIP through your normal signed-in university browser. The core does not collect usernames/passwords/cookies or bypass protected access. |
| HTTP 503 or timeouts | Check that your own authorized network can open the class. Some institutions restrict access by region. Retry later or use an authorized ZIP; do not pass your session token to unknown proxy services. |
| Adobe template error / HTML instead of ZIP | Use the authorized archive or local recording export, where available. A playback error may not imply that the archive exists. |
| `FFmpeg unavailable` | Run `doctor`. Install from the official source or use `--ffmpeg` with an existing absolute executable path. |
| `ffprobe required` | Supply the companion ffprobe binary on PATH or next to a normally named ffmpeg executable. For a board-only recording use `preview`. |
| Need audio only | Use `prepare --skip-transcript` and `export --format mp3`; don't download ASR models. |
| Whisper runtime missing / first-use download fails | Run `doctor`, check uv and network; use an authorized verified local Whisper model directory when available. Named models can need network on first run. For no ASR downloads use `--asr-offline`; for no environment provisioning use `--whisper-python` with your existing faster-whisper interpreter. Client environment variables may not be inherited. |
| CUDA unavailable | CPU int8 is the fallback; driver detection isn't library availability. The selected engine and actual run determine behavior. |
| External ASR unavailable | Supply an independently installed local executable/model and correct language. If not installed use Whisper, not an unexplained fallback. Avoid untrusted executables. |
| Low quality speech / overlapping microphones | Compare with visual material; optional `audio_focus` can select an archive publisher/role, but roles are not verified speaker identities and some speech is omitted. Do not claim a complete transcript. |
| No board or missing PDF | Check warnings. Whiteboard may be pen strokes with no typed text; open snapshots. Shared document reference may exist without original bytes. Supply authorized original file if needed. |
| MP4 fails without visual evidence | Use MP3/WAV, or supply authorized local screen video. A preview is not the original moving screen nor exact meeting layout. |
| MCP not connected | Run `lecture-mcp config --client <client>` and verify executable path, arguments and selected project. Review host permissions. A separate account/model login may be needed. |
| Codex noninteractive approval unavailable | Use the host's supported interactive approval flow; do not bypass the approval mechanism. A connection is not proof actual tools executed. |
| Cancel or interrupted export | `cancel_export` stops active async encoding; retry `start_export`. A completed file can be reused after restart; active job IDs don't survive server restart. |
| Interrupted ASR | Retry `transcribe_lecture` or `prepare` on the same input; existing audio reused. New OS locks release on process exit; leave `.transcribing.lock` alone. Legacy `.transcribing` marker: first verify old process stopped. Partial text isn't complete evidence. |
| Wrong notes or invented exam claim | Check source timestamp and image; ask your host to distinguish recorded instructor evidence from AI explanations, and verify the actual missing material. |

Local data defaults to your OS user cache / `lecture-mcp`; choose a private `--data-dir` outside tracked source. The program can emit sizeable WAVs and MP4s. Keep only the generated directories you need. Don't delete files while jobs are active. Never put course recordings, transcripts, session links or credentials in issue reports. Share sanitized error descriptions and synthetic reproductions.
