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
| Mid-job interruption or missing FFmpeg/ASR | Preserve usable evidence; clear missing material warning; resume appropriately | Atomic manifest with concurrent readers; exclusive transcription lock; failed/no-output runner preserves prior result; adapter checkpoint contract; actual process-kill recovery still needs validation |
| Exam notes vs presentation | Clear provenance, verified examples and exercises, natural language, source timestamps, AI additions separately labeled | Prompt contract; private board-based Persian sample reviewed with source timestamps; full-session quality remains pending |
| Optional external ASR | Explicit Persian auto-selection when runner configured; no UV; Whisper fallback only by policy or request; engine provenance and no overwrites on failure | Go mock/cross-platform contract tests; actual Linux native independent runner through CLI and MCP; native Windows/macOS still pending |
| Persian speech quality and speed | Validate independently on consented speech, compare models and focus | Local comparative evaluation of six models and native TinyASR; full authorized 112-minute archive tested via external CLI, synthetic/public-speech native MCP smoke; full-session human-reference WER still pending |
| Windows, Linux, macOS; Cursor/Codex/Claude | CLI and stdio contract; no extra LLM key; setup docs | Linux tests and race check; Windows/macOS/Linux amd64 cross-build succeeded; native CI and client verification before release |

Run:

    python scripts/test_asr_contract.py
    go test ./... -count=1
    go vet ./...
    go build -o bin/lecture-mcp ./cmd/lecture-mcp
    python scripts/smoke_mcp.py --binary bin/lecture-mcp
    python scripts/smoke_mcp.py --binary bin/lecture-mcp --media

Release gate: no unsupported/unverified features advertised as complete; no classroom material, credentials, tokens or personal paths in the repository; user approval before publishing.
