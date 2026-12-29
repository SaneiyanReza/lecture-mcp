# MVP verification matrix

Tests use synthetic media with no personal or classroom data in source control. "Supported" is not a promise to reconstruct missing archive assets.

| Scenario | Expected behavior | Verification |
|---|---|---|
| Whiteboard text and pen/line strokes, no screen share | Recovered typed text, snapshots and explicit missing screen warning | Go synthetic tests; authorized archive checked locally |
| Screen share with scene changes | Timestamped keyframes; retrieve images by MCP | FFmpeg integration test |
| Screen share missing media or inaccessible template | Warn; use authorized ZIP or original assets/video; never infer unseen content | Synthetic TLS valid ZIP, template/login pages, missing permission, rate limits, invalid archive, cross-host redirect |
| Multiple microphones or role changes | All speech by default; optional host/presenter/publisher subset; keep timestamps; roles are not professor identity | Synthetic role and real PCM isolation tests; anonymous real-archive metadata checked |
| No matching selected publisher | Explicit error, no silent fallback to all voices | Go test |
| MP3 or WAV request | Extract/export private local audio; no transcription/model setup | Go FFmpeg tests; MCP smoke with --media |
| Screen-only or board-only MP4 request | Reconstructed export must distinguish original moving video from sampled frames and avoid invented missing visuals | Synthetic original-motion test verifies changing colors, timed overlap and black gaps; actual MCP original-motion and preview export decode; a two-minute authorized board excerpt decoded previously |
| Embedded PPTX/DOCX/PDF vs remote-only references | Extract supported available bytes, preserve references and warn when bytes absent | Go slide tests |
| Expired session, HTTP failure, proxy or Iran-only access | Actionable recovery, authorized ZIP fallback, no secret in cache key | Synthetic TLS HTTP/error matrix, cache tests; real restricted-network access remains dependent on authorized source |
| Mid-job interruption or missing FFmpeg/ASR | Preserve usable evidence; clear missing material warning; resume appropriately | Atomic manifest with concurrent readers; exclusive transcription lock; failed/no-output runner preserves prior result; adapter checkpoint contract; OS lock process-kill/reacquire test, active-attempt isolation test; MCP cancellation of real FFmpeg and slow external test runner, successful retry and restart-cache reuse; abrupt kill of whole ASR process tree still needs validation |
| Exam notes vs presentation | Clear provenance, verified examples and exercises, natural language, source timestamps, AI additions separately labeled | Synthetic Persian evidence acceptance with scripted ASR and ordered slides; manual [client rubric](ACCEPTANCE.md); private board-based Persian sample reviewed; actual Codex native Windows one-prompt with scripted synthetic evidence produced a file meeting rubric; real authorized Persian lecture ZIP, 192 timestamped speech segments and 9 whiteboards: actual one-request Codex CLI on Windows produced and saved a Persian notebook; all 29 MCP calls completed, evidence links checked, and missing material/AI explanations separately labeled |
| Optional external ASR | Explicit Persian auto-selection when runner configured; no UV; Whisper fallback only by policy or request; engine provenance and no overwrites on failure | Go mock/cross-platform contract tests; actual Linux native independent runner through CLI and MCP; native Linux tested; native Windows/macOS compiled TinyASR runner still pending; actual Linux existing-Whisper Python offline public speech PASS with uv absent; independent Node WASM TinyASR through CLI and actual MCP succeeded with public speech and full authorized real class in separate private testing ; subsequent actual Windows Node WASM run completed the full class offline, and the real Codex CLI test above passed |
| Persian speech quality and speed | Validate independently on consented speech, compare models and focus | Local comparative evaluation of six models and native TinyASR; full authorized 112-minute archive tested via external CLI, synthetic/public-speech native MCP smoke; full-session human-reference WER still pending |
| Windows, Linux, macOS; Cursor/Codex/Claude | CLI and stdio contract; no extra LLM key; setup docs | Linux tests and race check; Windows/macOS/Linux amd64 cross-build succeeded; native CI required before release; Codex CLI Windows end-to-end passed; Cursor and Claude native agent workflow not verified |

Run:

    python scripts/test_asr_contract.py
    go test ./... -count=1
    go vet ./...
    go build -o bin/lecture-mcp ./cmd/lecture-mcp
    python scripts/smoke_mcp.py --binary bin/lecture-mcp
    python scripts/smoke_mcp.py --binary bin/lecture-mcp --media
    python scripts/acceptance_lecture.py --binary bin/lecture-mcp
    python scripts/test_cancel_mcp.py --binary bin/lecture-mcp

Release gate: no unsupported/unverified features advertised as complete; no classroom material, credentials, tokens or personal paths in the repository; user approval before publishing.

## TinyASR setup and exam-evidence safeguards (next release)

- Dry-run prints a plan with no downloads or writes; explicit consent required.
- Local verified uncompressed/compressed assets, pinned official HTTPS downloads, checksum and size verification, failed/cancelled/stale setup, no overwrite of corrupted existing install, separate runtime self-test on silence.
- Windows-compatible line endings for hash-pinned runner source; Node required and checked, not installed. Source tests and Go tests run in the matrix; actual model tests use `scripts/test_setup_tinyasr.py --binary <core> --assets-dir <verified-local-assets>` with separately acquired files, avoiding private recordings in CI.
- Recognition coverage summary reports recognized interval bounds and longest gaps, not ASR confidence or ground-truth speech coverage. The note template requires evidence coverage, warns that successful processing does not prove complete speech, and avoids retry loops when speech cannot be recognized.
- Local-online and offline setup tested on Linux; Windows/macOS target builds were cross-compiled. Prior v0.1.0-beta.1 real Windows Codex and Node integration passed; this next-version setup has not yet been executed on native Windows/macOS or through their native AI clients.
