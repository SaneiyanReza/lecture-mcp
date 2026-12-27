"""Local speech recognition adapter; never uploads the input audio."""
import argparse
import json
import os
from faster_whisper import WhisperModel

def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("audio")
    parser.add_argument("output")
    parser.add_argument("language")
    parser.add_argument("model")
    args = parser.parse_args()
    device = os.environ.get("LECTURE_MCP_WHISPER_DEVICE", "cpu")
    compute = os.environ.get("LECTURE_MCP_WHISPER_COMPUTE_TYPE", "int8" if device == "cpu" else "float16")
    model = WhisperModel(args.model, device=device, compute_type=compute)
    segments, _ = model.transcribe(
        args.audio, language=None if args.language == "auto" else args.language,
        vad_filter=True, beam_size=3
    )
    result = []
    for s in segments:
        if not s.text.strip():
            continue
        result.append({"start_ms": round(s.start * 1000), "end_ms": round(s.end * 1000), "text": s.text.strip()})
        if len(result) % 25 == 0:
            with open(args.output + ".progress", "w", encoding="utf-8") as progress:
                json.dump({"segments": len(result), "last_end_ms": result[-1]["end_ms"]}, progress)
    tmp = args.output + ".tmp"
    with open(tmp, "w", encoding="utf-8") as f:
        json.dump(result, f, ensure_ascii=False, indent=2)
    os.replace(tmp, args.output)

if __name__ == "__main__":
    main()
