"""Local speech recognition adapter; never uploads the input audio."""
import argparse
import json
import os
import wave
import ctypes
import sys
import numpy as np

def load_pcm(path):
    """Read the canonical WAV produced by LectureMCP, without PyAV version coupling."""
    with wave.open(path, "rb") as wav:
        if (wav.getnchannels(), wav.getsampwidth(), wav.getframerate(), wav.getcomptype()) != (1, 2, 16000, "NONE"):
            raise ValueError("expected 16 kHz mono 16-bit PCM WAV")
        samples = np.frombuffer(wav.readframes(wav.getnframes()), dtype="<i2").astype(np.float32)
    samples *= 1.0 / 32768.0
    return samples

def choose_device():
    requested = os.environ.get("LECTURE_MCP_WHISPER_DEVICE", "auto")
    if requested not in ("auto", "cpu", "cuda"):
        raise ValueError("device must be auto, cpu or cuda")
    if requested != "auto":
        return requested
    try:
        import ctranslate2
        if ctranslate2.get_cuda_device_count() == 0:
            return "cpu"
        libraries = ("cublas64_12.dll", "cublasLt64_12.dll", "cudnn64_9.dll") if sys.platform == "win32" else ("libcublas.so.12", "libcublasLt.so.12", "libcudnn.so.9")
        for library in libraries:
            ctypes.CDLL(library)
        return "cuda"
    except (OSError, RuntimeError, ImportError) as err:
        print("CUDA runtime unavailable; using CPU:", str(err), file=sys.stderr)
        return "cpu"

def write_json_atomic(path, value):
    temp = path + ".tmp"
    with open(temp, "w", encoding="utf-8") as f:
        json.dump(value, f, ensure_ascii=False)
    os.replace(temp, path)

def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("audio")
    parser.add_argument("output")
    parser.add_argument("language")
    parser.add_argument("model")
    parser.add_argument("--partial-path")
    parser.add_argument("--progress-path")
    args = parser.parse_args()
    device = choose_device()
    compute = os.environ.get("LECTURE_MCP_WHISPER_COMPUTE_TYPE", "int8" if device == "cpu" else "int8_float16")
    print("ASR device:", device, "compute type:", compute, file=sys.stderr)
    progress_path = args.progress_path or args.output + ".progress"
    write_json_atomic(progress_path, {"segments": 0, "last_end_ms": 0})
    from faster_whisper import WhisperModel
    samples = load_pcm(args.audio)
    model = WhisperModel(args.model, device=device, compute_type=compute)
    segments, _ = model.transcribe(
        samples, language=None if args.language == "auto" else args.language,
        vad_filter=True, beam_size=3
    )
    duration_ms = round(len(samples) / 16)
    result = []
    partial_path = args.partial_path or os.path.splitext(args.output)[0] + ".partial.json"
    def checkpoint():
        write_json_atomic(partial_path, result)
        write_json_atomic(progress_path, {"segments": len(result), "last_end_ms": result[-1]["end_ms"] if result else 0})
    checkpoint()
    for s in segments:
        if not s.text.strip():
            continue
        start_ms = max(0, round(s.start * 1000))
        end_ms = min(duration_ms, max(start_ms, round(s.end * 1000)))
        if start_ms >= duration_ms or end_ms <= start_ms:
            continue
        result.append({"start_ms": start_ms, "end_ms": end_ms, "text": s.text.strip()})
        if len(result) % 25 == 0:
            checkpoint()

    checkpoint()
    tmp = args.output + ".tmp"
    with open(tmp, "w", encoding="utf-8") as f:
        json.dump(result, f, ensure_ascii=False, indent=2)
    os.replace(tmp, args.output)

if __name__ == "__main__":
    main()
