# Changelog

## Unreleased / MVP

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
