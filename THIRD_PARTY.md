# Third-party components

LectureMCP is original Go code. It uses the official [Go MCP SDK](https://github.com/modelcontextprotocol/go-sdk) and its Go module dependencies, which retain their own licenses.

External programs/models are installed by the user or on first run:
- [FFmpeg](https://ffmpeg.org/legal.html): licensing depends on the selected build and configuration. Not bundled.
- [uv](https://github.com/astral-sh/uv): Python environment runner. Not bundled.
- [faster-whisper](https://github.com/SYSTRAN/faster-whisper): open-source speech recognition adapter; dependencies and model weights have separate licenses. Not bundled.

Adobe Connect is a product of Adobe. LectureMCP is independent and not affiliated with Adobe, Cursor, Anthropic, or any university. The archive download pattern is based on [Adobe documentation](https://helpx.adobe.com/adobe-connect/kb/troubleshoot-recording-issues.html). No third-party Adobe downloader source code is incorporated.
