# TinyASR setup

## Multilingual setup (v0.3 development candidate)

The new profile is separate from the verified Persian v0.2 installation. Review the chosen packs and paths, then confirm explicitly:

```sh
lecture-mcp setup tinyasr --multilingual --language fa,en --data-dir /private/study-data --client codex
lecture-mcp setup tinyasr --multilingual --language fa,en --data-dir /private/study-data --client codex --yes
```

Use `--language fa` for Persian only. Repeat the command with a supported exact spoken language (for example `es`) and the same data directory to add a new verified pack without replacing the runtime or existing packs. Auto speech language identification uses local TinyLID and Silero VAD on bounded voice samples; an uncertain result asks for the spoken language, and a missing pack asks for setup. No recording is uploaded and no model is downloaded during inference. The returned host config prefers the multilingual runner, including for unknown languages, and defaults to offline ASR. Whisper is optional and user-selectable. The model does not guarantee accurate code-switching or instructor recognition.

For offline setup use `--offline --assets-dir <verified-assets> --runner-dir <trusted-source> --yes`. Assets: pinned `tinyasr.wasm`, `tinylid.bin.gz`, `silero_vad.onnx.gz`, `UPSTREAM-LICENSE` (the upstream license file renamed locally), and the chosen `*.tzf.gz` packs. The independent runner source directory contains `runner.cjs`, `catalog.json`, and `LICENSE`. See exact pinned [catalog](../integrations/tinyasr-multilingual/catalog.json) and [runner guide](../integrations/tinyasr-multilingual/README.md). Portable automatic source retrieval requires the exact matching published release tag.

## Legacy Persian setup (v0.2.0-beta.1+)

This command requires v0.2.0-beta.1 or later.

Review the plan, then explicitly confirm:

    lecture-mcp setup tinyasr --language fa --data-dir /private/study-data --client codex
    lecture-mcp setup tinyasr --language fa --data-dir /private/study-data --client codex --yes

Use existing Node.js; the setup does not install software or mutate client settings. It downloads only pinned, hash-verified public TinyASR WASM/model files and the independent GPL runner source and license. The separate runner remains an operator-owned executable script; the MIT core release archive excludes it. The generated config defaults to offline ASR and selects the external engine for explicitly Persian speech. It does not silently replace a failed configured engine. Whisper is available for other languages and can use existing local Python/model or explicit opt-in downloads.

From source, give `--runner-dir ./integrations/tinyasr`. From a standalone v0.2.0-beta.1 core executable, the matching tagged runner source is fetched and verified with explicit consent. For air-gapped use, provide `--offline --assets-dir /path/to/verified-model --runner-dir /path/to/runner-source --yes`. The assets include `tinyasr.wasm` (upstream relaxed SIMD WASM renamed), `fa.tzf` or `fa.tzf.gz`, and `silero_vad.onnx` or `silero_vad.onnx.gz`. See [the independent integration guide](https://github.com/SaneiyanReza/lecture-mcp/tree/main/integrations/tinyasr) for exact sources and licensing.

If setup reports missing Node, install it independently from its official source or specify an existing `--node`. A corrupt existing installation is never overwritten automatically; choose a different `--install-dir` or inspect the invalid files yourself. No lecture content is sent by setup. The selected AI host may use cloud inference for generating notes.

## MCP Bundle (optional)

For compatible desktop hosts that support MCPB, the optional bundle installs a cross-platform core and a dependency-free local Node launcher. Choose a private data directory in the host's install form, and configure an existing FFmpeg command. Run the one-time TinyASR setup with the same data directory using the portable CLI; the bundle will reuse that verified default installation. No model or GPL runner is bundled, and no setup/download runs when the host launches the bundle. This is a separate installation option; use ordinary printed configuration for hosts that do not support MCPB. Node.js is required for the bundle. Windows x64, Linux x64/arm64 and macOS x64/arm64 binaries are included; cross-build is not native host validation.

Do not claim a one-click install for Cursor/Codex clients that do not support the bundle format. The ordinary portable core remains independent of Node for media-only use.
