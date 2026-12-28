"""Exercise the actual Python adapter with an offline deterministic speech-engine stub."""
import json
import os
from pathlib import Path
import runpy
import sys
import tempfile
import types
import wave

class FakeWhisper:
    def __init__(self, *args, **kwargs):
        pass

    def transcribe(self, samples, **kwargs):
        assert len(samples) == 16000
        def segments():
            for i in range(30):
                yield types.SimpleNamespace(start=i * .03, end=(i + 1) * .03, text="synthetic")
            yield types.SimpleNamespace(start=.9, end=1.2, text="bounded")
            yield types.SimpleNamespace(start=1.1, end=1.3, text="outside")
        return segments(), None

def main():
    sys.modules["faster_whisper"] = types.SimpleNamespace(WhisperModel=FakeWhisper)
    os.environ["LECTURE_MCP_WHISPER_DEVICE"] = "cpu"
    with tempfile.TemporaryDirectory() as td:
        root = Path(td)
        audio = root / "fixture.wav"
        with wave.open(str(audio), "wb") as f:
            f.setnchannels(1)
            f.setsampwidth(2)
            f.setframerate(16000)
            f.writeframes(b"\x00\x00" * 16000)
        attempt = root / "attempt"
        attempt.mkdir()
        output = attempt / "result.json"
        progress = root / "progress.json"
        partial = root / "partial.json"
        sys.argv = ["transcribe.py", str(audio), str(output), "fa", "small", "--partial-path", str(partial), "--progress-path", str(progress)]
        adapter = Path(__file__).resolve().parents[1] / "internal/lecture/transcribe.py"
        runpy.run_path(str(adapter), run_name="__main__")
        result = json.loads(output.read_text())
        assert len(result) == 31 and result[-1]["end_ms"] == 1000
        assert json.loads(partial.read_text()) == result
        assert json.loads(progress.read_text()) == {"segments": 31, "last_end_ms": 1000}
        print("PASS: ASR attempt output, final partial checkpoint, bounded timestamps")

if __name__ == "__main__":
    main()
