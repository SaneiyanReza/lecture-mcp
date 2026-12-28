# External ASR runner protocol (v1)

The independent local runner is configured by the operator, never supplied in a tool call.
LectureMCP does not ship a particular runner or external model; the generic protocol
allows separately installed offline speech-recognition implementations.

## Configuration

- `--asr-engine auto|whisper|external`: auto chooses the external engine **only** when
  a runner is configured and spoken-language code is explicitly fa/fa-IR. Otherwise
  auto chooses Whisper. Select external explicitly for a trusted runner that supports
  another language.
- `--asr-runner /absolute/path/to/executable` and optional `--asr-model /absolute/local/path`
  are operator configuration for the CLI or `serve`. MCP calls can request the engine
  by name, not configure a binary or model path. `--model` is a Whisper model selection.
- An explicit request to change an existing transcript's engine requires
  `transcribe_lecture` with `force=true`, or CLI `transcribe`. Reusing cache without an
  explicit language/engine policy preserves existing evidence. Failed replacement
  retains the previous successful transcript.

## Process interface

LectureMCP runs the executable without a shell, in a private attempt directory with a
minimal environment, and passes arguments:

    runner --input /absolute/input.wav --output /absolute/result.json --language fa       --partial-path /absolute/transcript.partial.json       --progress-path /absolute/transcript.json.progress       --model /absolute/operator-model-path

The optional `--model` argument is passed only when configured. Input is local RIFF
16 kHz mono signed PCM16 WAV. Output JSON is a UTF-8 array of chronological segments:

    [{"start_ms":0,"end_ms":1200,"text":"A synthetic example."}]

Start/end times are integers in milliseconds on the input timeline, not a shortened
speech-only timeline. Text must be nonempty; segment end is after start and at most
the actual WAV duration; starts are nondecreasing. Exit 0 only after writing the
final complete array (empty array for silence); nonzero means failed transcription.
Final JSON is validated and isolated from earlier results by a unique attempt path.

A runner may atomically write incremental arrays to --partial-path and progress
objects such as `{"segments":1,"last_end_ms":1200}` to --progress-path, then always
write complete result to --output. Partial evidence must not be presented as complete.
Do not log speech, credentials, or personal data, and do not send lecture content
over a network. The local process runs with the operator's permissions; a configured
runner must be trusted, not assumed sandboxed.

## Testing

    go test ./...
    go test -race ./...
    python scripts/smoke_mcp.py --binary bin/lecture-mcp --media
    python scripts/smoke_mcp.py --binary bin/lecture-mcp       --external-runner /path/to/runner --external-model /path/to/model       --speech-fixture /path/to/authorized-short-speech.wav --language fa

The optional smoke requires a separately installed compatible runner, model and a
short authorized PCM WAV with actual speech; it builds a local archive with a synthetic
whiteboard, verifies real MCP speech evidence without uv, and checks reuse and protection
against silent engine replacement. No audio or external model weights are in the repo.

## License boundary

The protocol and MIT core are engine-agnostic. A separately built TinyASR-based
runner and the TinyASR model/library are covered by GPL-3.0-or-later. The core does
not link, embed, download, or distribute that implementation. A separate process
is an engineering boundary, not a guarantee of how every distribution will be
treated legally; review obligations before distributing any combined packages.

An optional `--asr-runner-script /absolute/local/script` can be configured by the operator at startup when the runner is an existing interpreter (for example Node.js). This path is prepended as one fixed first argument before the file protocol flags; no shell, user-supplied script tool arguments or arbitrary command strings are accepted. Selection remains independent of the requested notes language. Verified local dependencies and license obligations are the operator's responsibility. The core never downloads or executes a script chosen by the MCP caller.
