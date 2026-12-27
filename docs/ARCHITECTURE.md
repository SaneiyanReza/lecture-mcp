# Architecture

The CLI and MCP stdio server share the internal/lecture package.

- Archive adapter: resolves an authorized HTTPS download or local ZIP; bounded safe extraction.
- Evidence extraction: Adobe mainstream stream events align decoded PCM audio; ftcontent whiteboard change events reconstruct temporal page state; PDF/Office assets are retained.
- Local ASR adapter: uv runs a pinned faster-whisper package in a local Python 3.12 environment. The model weights are downloaded locally on first use.
- Manifest: normalized lecture ID, title, provider, duration in milliseconds, transcript segments, whiteboard snapshots, asset references, completeness warnings.
- MCP: starts one local processing job at a time; clients poll status and read content windows using next_ms. Board and slide indices identify related evidence. The host generates notes using the provided exam-note template.

The current adapter supports a subset of Adobe archive formats and no other meeting provider. External dependencies are not bundled. Data stays in a private local directory until the MCP host requests it. No authentication bypass, external note-generation service, database, or web API.
