"""Local speech recognition adapter; never uploads the input audio."""
import argparse
import json
import os
import wave
import numpy as np

def load_pcm(path):
    """Read the canonical WAV produced by LectureMCP, without PyAV version coupling."""
    with wave.open(path, "rb") as wav:
        if (wav.getnchannels(), wav.getsampwidth(), wav.getframerate(), wav.getcomptype()) != (1, 2, 16000, "NONE"):
            raise ValueError("expected 16 kHz mono 16-bit PCM WAV")
        samples = np.frombuffer(wav.readframes(wav.getnframes()), dtype="<i2").astype(np.float32)
    samples *= 1.0 / 32768.0
    return samples

def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("audio")
    parser.add_argument("output")
    parser.add_argument("language")
    parser.add_argument("model")
    args = parser.parse_args()
    device = os.environ.get("LECTURE_MCP_WHISPER_DEVICE", "cpu")
    compute = os.environ.get("LECTURE_MCP_WHISPER_COMPUTE_TYPE", "int8" if device == "cpu" else "float16")
    from faster_whisper import WhisperModel
    samples = load_pcm(args.audio)
    model = WhisperModel(args.model, device=device, compute_type=compute)
    segments, _ = model.transcribe(
        samples, language=None if args.language == "auto" else args.language,
        vad_filter=True, beam_size=3
    )
    duration_ms = round(len(samples) / 16)
    result = []
    for s in segments:
        if not s.text.strip():
            continue
        start_ms = max(0, round(s.start * 1000))
        end_ms = min(duration_ms, max(start_ms, round(s.end * 1000)))
        if start_ms >= duration_ms or end_ms <= start_ms:
            continue
        result.append({"start_ms": start_ms, "end_ms": end_ms, "text": s.text.strip()})
        if len(result) % 25 == 0:
            with open(args.output + ".progress", "w", encoding="utf-8") as progress:
                json.dump({"segments": len(result), "last_end_ms": result[-1]["end_ms"]}, progress)
    tmp = args.output + ".tmp"
    with open(tmp, "w", encoding="utf-8") as f:
        json.dump(result, f, ensure_ascii=False, indent=2)
    os.replace(tmp, args.output)

if __name__ == "__main__":
    main()
