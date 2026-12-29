# Third-party components

LectureMCP is original Go code. It uses the official [Go MCP SDK](https://github.com/modelcontextprotocol/go-sdk) and its Go module dependencies, which retain their own licenses.

External programs/models are installed by the user or on first run:
- [FFmpeg](https://ffmpeg.org/legal.html): licensing depends on the selected build and configuration. Not bundled.
- [uv](https://github.com/astral-sh/uv): Python environment runner. Not bundled.
- [faster-whisper](https://github.com/SYSTRAN/faster-whisper): open-source speech recognition adapter; dependencies and model weights have separate licenses. Not bundled.

Adobe Connect is a product of Adobe. LectureMCP is independent and not affiliated with Adobe, Cursor, Anthropic, or any university. The archive download pattern is based on [Adobe documentation](https://helpx.adobe.com/adobe-connect/kb/troubleshoot-recording-issues.html). No third-party Adobe downloader source code is incorporated.


## Optional independently configured ASR executable

The MIT LectureMCP core provides an engine-agnostic local file protocol and does not include TinyASR code, weights, or binary. The legacy v0.2 pinned TinyASR runtime revision was GPL-3.0-or-later. The v0.3 multilingual upstream snapshot lists Apache-2.0 for source/model; the LectureMCP independent runners remain GPL-3.0-or-later. Review exact artifact revision, model card, Silero VAD license and notices; no relicensing of previously pinned artifacts is implied. Operators must obtain and use separately installed executables according to their respective licenses. This design does not by itself establish the licensing treatment of a particular combined distribution; review before packaging or publishing.

## Notices for distributed core binaries

- Go MCP SDK v1.0.0: [MIT license](licenses/go-mcp-sdk-MIT.txt).
- JSON Schema Go v0.3.0: [MIT license](licenses/jsonschema-go-MIT.txt).
- URI Template v3.0.2: [BSD license](licenses/uritemplate-BSD.txt).
- Go standard library/runtime: [BSD license](licenses/go-standard-library-BSD.txt).

These notices accompany portable archives. Optional separately acquired ASR executables and models are not included.

## Optional integration source (separate license)

The root MIT license applies to the core; the independent source in [integrations/tinyasr](integrations/tinyasr/README.md) is under GPL-3.0-or-later, with the full license in that directory. The opt-in setup downloads pinned official upstream artifacts directly to operator-selected private storage and verifies SHA-256. Core archives do not include the independent runner, TinyASR binaries or model weights. See upstream source and model notices in the integration guide.

The [multilingual runner](integrations/tinyasr-multilingual/README.md) is also separately GPL-3.0-or-later. Its catalog identifies exact upstream revisions and compressed model pack checksums. Setup obtains the upstream runtime license separately and verifies it; it does not bundle model weights or runner code in the MIT executable.
