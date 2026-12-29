"""Synthetic Persian lecture evidence acceptance test, NOT speech recognition or LLM generation.

Uses a fake ASR executable built from Go test code, tones (not voices), fake archive
metadata, and original handcrafted text. No private inputs, API keys, or network.
Requires FFmpeg and Go; run from the repository root after building the CLI.
"""
import argparse
import io
import json
import os
import subprocess
import tempfile
import time
import zipfile
from pathlib import Path

TRANSCRIPT = [
    {"start_ms": 4000, "end_ms": 9000, "text": "مدرس: در Write-through، هر نوشتن به کش و حافظهٔ اصلی می‌رسد."},
    {"start_ms": 19000, "end_ms": 23000, "text": "دانشجو: پس Write-back همیشه سریع‌تره؟"},
    {"start_ms": 25000, "end_ms": 33000, "text": "مدرس: نه؛ برای امتحان، زمان نوشتن در حافظه و نقش Dirty bit را مقایسه کنید."},
    {"start_ms": 35000, "end_ms": 42000, "text": "مدرس: تمرین: اگر خط تغییرکرده از کش خارج شود، چه می‌شود؟"},
]
BOARD = "Write-back → Dirty bit → write on eviction"


def make_archive(root, ffmpeg):
    p = root / "lecture-fixture.zip"
    slide = io.BytesIO()
    with zipfile.ZipFile(slide, "w") as z:
        z.writestr("ppt/slides/slide2.xml", '<root><t>Dirty bit</t></root>')
        z.writestr("ppt/slides/slide1.xml", '<root><t>Write-through</t></root>')
    # Tones only mark overlapping streams; the scripted ASR result is not derived from them.
    for i, duration in [(1, 45), (2, 4)]:
        subprocess.run([ffmpeg, "-nostdin", "-v", "error", "-f", "lavfi", "-i", f"sine=frequency={330*i}:duration={duration}", "-c:a", "libmp3lame", "-f", "flv", str(root / f"cameraVoip_0_{i}.flv")], check=True)
    with zipfile.ZipFile(p, "w") as z:
        z.writestr("ftcontent1.xml", f'<root><Message time="12000"><String>set_WB_So_0</String><Array><Object><code>change</code><name>1</name><newValue><type>text</type><htmlText>{BOARD}</htmlText></newValue></Object></Array></Message></root>')
        z.writestr("mainstream.xml", '''<root>
<Message time="0"><Object><id>11</id><role>owner</role></Object><Object><id>22</id><role>participant</role></Object></Message>
<Message time="0"><String>streamAdded</String><Object><streamName>cameraVoip_0_1</streamName><streamPublisherID>11</streamPublisherID><startTime>0</startTime></Object></Message>
<Message time="19000"><String>streamAdded</String><Object><streamName>cameraVoip_0_2</streamName><streamPublisherID>22</streamPublisherID><startTime>19000</startTime></Object></Message>
<Message time="30000"><documentDescriptor><theName>missing.pdf</theName><theType>pdf2swf</theType><scoID>404</scoID></documentDescriptor></Message>
<Message time="45000"/></root>''')
        z.writestr("cache-policy.pptx", slide.getvalue())
        for i in [1, 2]:
            f = root / f"cameraVoip_0_{i}.flv"
            z.write(f, f.name)
    return p


class Client:
    def __init__(self, command):
        self.p = subprocess.Popen(command, stdin=subprocess.PIPE, stdout=subprocess.PIPE, stderr=subprocess.PIPE)
        self.n = 0

    def rpc(self, method, params=None, notify=False):
        self.n += 1
        req = {"jsonrpc": "2.0", "method": method}
        if params is not None:
            req["params"] = params
        if not notify:
            req["id"] = self.n
        self.p.stdin.write((json.dumps(req) + "\n").encode())
        self.p.stdin.flush()
        if notify:
            return
        while True:
            line = self.p.stdout.readline()
            if not line:
                raise RuntimeError("MCP closed: " + self.p.stderr.read().decode(errors="replace"))
            result = json.loads(line)
            if result.get("id") == self.n:
                assert "error" not in result, result
                return result["result"]

    def call(self, name, args, raw=False):
        result = self.rpc("tools/call", {"name": name, "arguments": args})
        assert not result.get("isError"), result
        return result["content"] if raw else json.loads(result["content"][0]["text"])

    def wait(self, job):
        deadline = time.monotonic() + 90
        while job["state"] == "running" and time.monotonic() < deadline:
            time.sleep(.1)
            job = self.call("get_status", {"id": job["id"]})
        assert job["state"] != "running", job
        return job

    def close(self):
        self.p.terminate()
        self.p.wait(timeout=10)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--binary", required=True)
    parser.add_argument("--ffmpeg", default="ffmpeg")
    parser.add_argument("--go", default="go")
    args = parser.parse_args()
    with tempfile.TemporaryDirectory(prefix="lecture-acceptance-") as temp:
        root = Path(temp)
        fixture = make_archive(root, args.ffmpeg)
        model = root / "scripted-model"
        model.mkdir()
        (model / "fixture-mode").write_text("scripted-lecture", encoding="utf-8")
        (model / "fixture-transcript.json").write_text(json.dumps(TRANSCRIPT, ensure_ascii=False), encoding="utf-8")
        runner = root / ("fake-asr.exe" if os.name == "nt" else "fake-asr")
        subprocess.run([args.go, "test", "-c", "-o", str(runner), "./internal/lecture"], check=True)
        client = Client([str(Path(args.binary).resolve()), "serve", "--data-dir", str(root / "data"), "--ffmpeg", args.ffmpeg, "--asr-runner", str(runner), "--asr-model", str(model), "--uv", "nonexistent-uv"])
        try:
            init = client.rpc("initialize", {"protocolVersion": "2025-06-18", "capabilities": {}, "clientInfo": {"name": "synthetic-acceptance", "version": "1"}})
            assert "never require a manually supplied lecture ID" in init["instructions"]
            client.rpc("notifications/initialized", notify=True)
            # Media-only: only ZIP input, no ID and no ASR.
            start = time.monotonic()
            job = client.wait(client.call("prepare_lecture", {"input": str(fixture), "skip_transcript": True}))
            assert job["state"] == "partial" and job["summary"]["transcript_segments"] == 0, job
            lecture = job["id"]
            media = client.call("export_audio", {"id": lecture, "format": "mp3"})
            assert Path(media["path"]).stat().st_size == media["bytes"]
            subprocess.run([args.ffmpeg, "-nostdin", "-v", "error", "-i", media["path"], "-f", "null", "-"], check=True)
            print(f"PASS media-only, MP3 decodes, no transcript ({time.monotonic()-start:.2f}s)")
            # Notes: same original ZIP, actual server resumes extraction cache and invokes fake ASR.
            start = time.monotonic()
            request = {"input": str(fixture), "language": "fa"}
            job = client.wait(client.call("prepare_lecture", request))
            assert job["id"] == lecture and job["state"] == "complete", job
            assert job["summary"]["transcript_segments"] == len(TRANSCRIPT), job
            assert len(job["summary"]["speakers"]) == 2
            assert "presentation" in job["next_action"] and "export" in job["next_action"]
            ref = [s for s in job["summary"]["slides"] if s.get("source") == "reference-only"]
            assert len(ref) == 1 and ref[0]["name"] == "missing.pdf"
            slides = job["summary"]["slides"]
            missing = client.call("get_slide", {"id": lecture, "index": slides.index(ref[0])})
            assert "absent" in missing["warning"] and "text" not in missing
            available = client.call("get_slide", {"id": lecture, "index": next(i for i,s in enumerate(slides) if s.get("source") == "embedded")})
            assert available["text"].index("Write-through") < available["text"].index("Dirty bit")
            seen = set()
            boards = []
            current = 0
            while current is not None:
                page = client.call("get_lecture_content", {"id": lecture, "start_ms": current, "window_ms": 10000})
                assert page["transcript_state"] == "complete"
                seen.update((s["start_ms"], s["end_ms"], s["text"]) for s in page["transcript"])
                boards.extend(page["boards"])
                current = page.get("next_ms")
            assert seen == {(s["start_ms"], s["end_ms"], s["text"]) for s in TRANSCRIPT}
            assert any(b["time_ms"] == 12000 and BOARD in b["text"] for b in boards)
            image = client.call("get_whiteboard", {"id": lecture, "index": boards[0]["index"]}, raw=True)
            assert any(i["type"] == "image" for i in image)
            prompt = client.call("get_exam_note_template", {}, raw=True)[0]["text"]
            for clause in ["no speaker diarization", "immediately after each suggested audience question", "AI-derived", "none verified", "compact, exam-first notebook", "Remove repeated definitions", "suggested study topic for an assigned exercise", "Do not repeatedly retrieve identical windows", "check the approximate word count", "Do not quote uncertain ASR wording as verbatim"]:
                assert clause in prompt, clause
            print(f"PASS full evidence, speaker-role caveat, timed board, ordered embedded slides, missing slide, and separate output-mode instructions ({time.monotonic()-start:.2f}s)")
            start = time.monotonic()
            cached = client.call("prepare_lecture", request)
            assert cached["state"] == "complete" and cached["id"] == lecture
            print(f"PASS cached prepare ({time.monotonic()-start:.3f}s)")
            print("LIMIT: scripted ASR and MCP evidence contract only; not a natural-language agent/ASR accuracy test.")
        finally:
            client.close()


if __name__ == "__main__":
    main()
