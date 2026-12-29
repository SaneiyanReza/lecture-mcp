"""Black-box test of the stdio MCP transport (no private fixture required)."""
import argparse
import json
import subprocess
import tempfile
import zipfile
import wave
from pathlib import Path
import time

def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("--binary", required=True)
    parser.add_argument("--fixture", help="Optional authorized recording ZIP")
    parser.add_argument("--ffmpeg", default="ffmpeg")
    parser.add_argument("--media", action="store_true", help="Generate synthetic audio and exercise actual MP3 export")
    parser.add_argument("--external-runner",help="Absolute path of an independently installed local ASR runner")
    parser.add_argument("--external-runner-script",help="Optional locally trusted script for the configured interpreter")
    parser.add_argument("--external-model",help="Absolute local model path for that runner")
    parser.add_argument("--speech-fixture",help="Authorized 16kHz mono WAV containing intelligible speech, for optional real ASR smoke")
    parser.add_argument("--language",default="fa")
    parser.add_argument("--multilingual", action="store_true", help="Test the configured multilingual profile and durable provenance")
    args = parser.parse_args()
    external = bool(args.external_runner or args.external_model or args.speech_fixture or args.external_runner_script)
    if external and not (args.external_runner and args.external_model and args.speech_fixture):
        parser.error("external smoke needs --external-runner, --external-model and --speech-fixture")
    if external and (args.media or args.fixture):
        parser.error("external speech smoke builds its own archive; run separately from --media/--fixture")
    with tempfile.TemporaryDirectory(prefix="lecture-mcp-smoke-") as directory:
        root = Path(directory)
        fixture = args.fixture
        if not fixture:
            fixture = str(root / "synthetic.zip")
            with zipfile.ZipFile(fixture, "w") as archive:
                archive.writestr("ftcontent1.xml", """<root><Message time="1000"><String>set_WB_So_0</String><Array><Object><code>change</code><name>1</name><newValue><type>text</type><htmlText>Example</htmlText></newValue></Object></Array></Message></root>""")
        if args.media and not args.fixture:
            tone = root / "cameraVoip_0_1.flv"
            subprocess.run([args.ffmpeg, "-nostdin", "-v", "error", "-f", "lavfi", "-i", "sine=frequency=440:duration=2", "-c:a", "libmp3lame", "-f", "flv", str(tone)], check=True)
            screen = root / "screenshare_0_1.flv"
            subprocess.run([args.ffmpeg, "-nostdin", "-v", "error", "-f", "lavfi", "-i", "color=c=red:s=320x240:d=2", "-c:v", "flv", "-f", "flv", str(screen)], check=True)
            with zipfile.ZipFile(fixture, "a") as archive:
                archive.write(tone,tone.name)
                archive.write(screen,screen.name)
                archive.writestr("mainstream.xml",' <root><Message time="0"><Object><id>1</id><role>owner</role></Object></Message><Message time="0"><String>streamAdded</String><Object><streamName>cameraVoip_0_1</streamName><streamPublisherID>1</streamPublisherID><startTime>0</startTime></Object></Message><Message time="0"><String>streamAdded</String><Object><streamName>screenshare_0_1</streamName><streamType>screenShare</streamType><startTime>0</startTime></Object></Message><Message time="2000"/></root>')
        if external:
            audio=root/"cameraVoip_0_1.flv"
            with wave.open(args.speech_fixture,"rb") as wav:
                duration_ms=round(1000*wav.getnframes()/wav.getframerate())
            subprocess.run([args.ffmpeg,"-nostdin","-v","error","-i",args.speech_fixture,"-ar","22050","-ac","1","-c:a","libmp3lame","-f","flv",str(audio)],check=True)
            with zipfile.ZipFile(fixture,"a") as archive:
                archive.write(audio,audio.name)
                archive.writestr("mainstream.xml",f'<root><Message time="0"><Object><id>1</id><role>owner</role></Object></Message><Message time="0"><String>streamAdded</String><Object><streamName>cameraVoip_0_1</streamName><streamPublisherID>1</streamPublisherID><startTime>0</startTime></Object></Message><Message time="{duration_ms}"/></root>')
        command=[args.binary,"serve","--data-dir",str(root/"data"),"--ffmpeg",args.ffmpeg]
        if external:
            command += ["--asr-runner",str(Path(args.external_runner).resolve()),"--asr-model",str(Path(args.external_model).resolve()),"--uv","nonexistent-uv"]
            if args.multilingual:
                command += ["--prefer-external-auto", "--asr-offline"]
            if args.external_runner_script:
                command += ["--asr-runner-script",str(Path(args.external_runner_script).resolve())]
        p = subprocess.Popen(
            command,
            stdin=subprocess.PIPE, stdout=subprocess.PIPE, stderr=subprocess.PIPE,
            text=False
        )
        counter = 0

        def rpc(method, params=None, notify=False):
            nonlocal counter
            counter += 1
            query = {"jsonrpc": "2.0", "method": method}
            if params is not None:
                query["params"] = params
            if not notify:
                query["id"] = counter
            p.stdin.write((json.dumps(query) + "\n").encode("utf-8"))
            p.stdin.flush()
            if notify:
                return None
            while True:
                line = p.stdout.readline()
                if not line:
                    raise RuntimeError("MCP server closed unexpectedly: " + p.stderr.read().decode("utf-8", errors="replace"))
                response = json.loads(line)
                if response.get("id") != counter:
                    continue
                if "error" in response:
                    raise RuntimeError(response["error"])
                return response["result"]

        def call(name, arguments):
            answer = rpc("tools/call", {"name": name, "arguments": arguments})
            if answer.get("isError"):
                raise RuntimeError(answer["content"])
            return answer["content"]

        try:
            rpc("initialize", {"protocolVersion": "2025-06-18", "capabilities": {}, "clientInfo": {"name": "smoke-test", "version": "0.1.0"}})
            rpc("notifications/initialized", notify=True)
            tools = {t["name"] for t in rpc("tools/list")["tools"]}
            assert {"prepare_lecture", "transcribe_lecture", "get_status", "get_lecture_content", "get_whiteboard", "get_visual", "get_slide", "get_exam_note_template", "export_audio", "export_video_preview", "export_video"} <= tools
            request={"input":fixture,"skip_transcript":not external}
            if external:
                request["language"]=args.language
            result = json.loads(call("prepare_lecture", request)[0]["text"])
            assert result["state"] == "running"
            lecture_id = result["id"]
            deadline = time.monotonic() + 600
            while time.monotonic() < deadline:
                status = json.loads(call("get_status", {"id": lecture_id})[0]["text"])
                if status["state"] != "running":
                    break
                time.sleep(1)
            assert status["state"] == ("complete" if external else "partial"), status
            assert status["summary"]["board_snapshots"] > 0
            content = json.loads(call("get_lecture_content", {"id": lecture_id, "start_ms": 0})[0]["text"])
            assert "boards" in content
            if external:
                assert status["summary"]["transcript_engine"]=="external" and status["summary"]["transcript_segments"]>0
                assert content["transcript_engine"]=="external" and content["transcript"]
                if args.multilingual:
                    provenance=status["summary"]["transcript_provenance"]
                    assert provenance["variant"]=="tinyasr-multilingual" and provenance["detected_language"] and provenance["model_pack"]
                    assert content["transcript_provenance"]==provenance
                    print("PASS: durable multilingual language/pack/engine provenance")
                cached=json.loads(call("prepare_lecture",request)[0]["text"])
                assert cached["id"]==lecture_id and cached["state"]=="complete"
                try:
                    call("transcribe_lecture",{"id":lecture_id,"asr_engine":"whisper","language":args.language})
                except RuntimeError as err:
                    assert "force=true" in str(err)
                else:
                    raise AssertionError("changing engines must not silently overwrite an existing transcript")
                print("PASS: actual external ASR over MCP, no UV, cached result, explicit replacement protection")
            board = call("get_whiteboard", {"id": lecture_id, "index": 0})
            assert any(item["type"] == "image" and item["mimeType"] == "image/png" for item in board)
            assert "Professor" in call("get_exam_note_template", {})[0]["text"]
            if args.media:
                assert status["summary"]["audio_available"]
                output = json.loads(call("export_audio", {"id": lecture_id, "format": "mp3"})[0]["text"])
                assert output["format"] == "mp3" and Path(output["path"]).stat().st_size == output["bytes"]
                subprocess.run([args.ffmpeg,"-nostdin","-v","error","-i",output["path"],"-f","null","-"],check=True)
                print("PASS: actual MCP MP3 export and decode, no ASR")
                if status["summary"]["screen_snapshots"] > 0:
                    frame = call("get_visual", {"id": lecture_id, "index": 0})
                    assert any(item["type"] == "image" for item in frame)
                preview = json.loads(call("export_video_preview", {"id": lecture_id})[0]["text"])
                assert preview["kind"] == "sampled-evidence-preview" and Path(preview["path"]).stat().st_size == preview["bytes"]
                subprocess.run([args.ffmpeg,"-nostdin","-v","error","-i",preview["path"],"-map","0:v:0","-map","0:a:0","-f","null","-"],check=True)
                print("PASS: actual MCP MP4 preview and decode, no ASR")
                motion = json.loads(call("export_video", {"id": lecture_id, "mode": "auto"})[0]["text"])
                assert motion["kind"] == "screen-motion-reconstruction" and Path(motion["path"]).stat().st_size == motion["bytes"]
                subprocess.run([args.ffmpeg,"-nostdin","-v","error","-i",motion["path"],"-map","0:v:0","-map","0:a:0","-f","null","-"],check=True)
                print("PASS: actual MCP original screen-motion MP4 and decode, no ASR")
            print("PASS: stdio initialize, tools/list, prepare/status, content/image, exam template")
        finally:
            p.terminate()
            p.wait(timeout=10)

if __name__ == "__main__":
    main()
