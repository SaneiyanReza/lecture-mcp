# Changelog

## Unreleased — v0.3.0-beta.1 candidate

- Opt-in multilingual TinyASR setup with independently verified language packs, local TinyLID detection, VAD and offline-by-default operation. Adds one language pack at a time without changing existing setup.
- Explicit TinyASR engine selection; legacy Persian profile and optional Whisper compatibility retained. Missing packs, mixed-language signals, and uncertain detection report actionable errors, without hidden downloads or fallback.
- Durable transcript engine variant, selected language, pack and LID confidence; cache mismatch and replacement protection. Media-only requests still skip speech recognition.

## 0.2.0-beta.1 (early beta)

- Explicit, hash-verified Persian TinyASR setup with plan-only default, consent, offline import, independent GPL runner, local self-test and host configuration generation.
- Recognition coverage summary, uncertainty about unrecognized gaps, and stronger exam-note evidence prompts, including compact exam-first defaults and deduplication of repetitive evidence requests.
- Optional cross-platform MCPB bundle with local verified setup reuse and a manually gated Registry publishing workflow (registration requires separate verification).
- Existing local CLI/MCP workflows and media-only operations remain independent of model installation.

## 0.1.0-beta.1 (early beta)

- Windows atomic manifest reads and updates now retry transient file-sharing violations without deleting previous evidence.
- Portable core packaging with third-party notices, print-only host config, asynchronous media export/cancellation and offline explicit Whisper interpreter setup.
- Actual Windows Codex CLI end-to-end Persian notebook workflow validated with independently configured ASR; no private classroom material is included.

- Operator-configured external ASR file protocol, optional Persian auto-selection, transcript engine provenance and explicit replacement protection.
- Validate external timestamps against canonical PCM and isolate executable configuration from MCP requests. Existing Whisper workflow remains available.

- Export original moving archived screen-share tracks as time-aligned MP4 when available, with explicit screen/preview/auto modes and black gaps.
- Atomic manifest/progress writes, transcription lock acquired before focus changes, isolated ASR attempts and previous-result preservation on failure.
- Regression tests for overlapping screen streams, frame motion, recovery and adapter checkpoints.

- Reconstructed sampled-evidence MP4 preview, with honest missing-asset and rendering limitations.
- Recognize template/login HTML and common HTTP failures; test authorized ZIP and redirects using synthetic TLS fixtures.
- SOCKS model-download configuration support while keeping verified local model workflow offline.

- Optional microphone focus by anonymous archive publisher ID or room role; preserve original mixed audio and disclose attribution limits.
- Export MP3/WAV on demand without transcription, via CLI and MCP.
- Document Codex MCP configuration and adapt evidence-based output to presentation requests.

- One-link workflow with session-free recording fingerprints, local cache reuse, stage progress and partial transcript evidence.
- Resume transcription by the existing lecture ID; reuse a local model and auto-select GPU only if compatible libraries are present.
- Added a prerequisite doctor command and MCP server instructions for the exam-note workflow.

- Recover timestamped screen-share keyframes with MCP get_visual, and optionally ingest authorized local screen video.
- Recognize shared PDF/PPTX references when source files are missing.
- Read canonical PCM directly for Whisper to avoid PyAV compatibility errors; support offline model directories.

- Local CLI and stdio MCP server.
- Adobe Connect ZIP and authorized HTTPS download.
- Time-aligned audio extraction and whiteboard snapshots.
- Local transcription adapter, structured evidence windows and exam-note template.
- Synthetic unit tests and MCP smoke test.
