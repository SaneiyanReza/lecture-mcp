"""Black-box test of the stdio MCP transport (no private fixture required)."""
import argparse
import json
import subprocess
import tempfile
import zipfile
from pathlib import Path
import time

def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("--binary", required=True)
    parser.add_argument("--fixture", help="Optional authorized recording ZIP")
    parser.add_argument("--ffmpeg", default="ffmpeg")
    args = parser.parse_args()
    with tempfile.TemporaryDirectory(prefix="lecture-mcp-smoke-") as directory:
        root = Path(directory)
        fixture = args.fixture
        if not fixture:
            fixture = str(root / "synthetic.zip")
            with zipfile.ZipFile(fixture, "w") as archive:
                archive.writestr("ftcontent1.xml", """<root><Message time="1000"><String>set_WB_So_0</String><Array><Object><code>change</code><name>1</name><newValue><type>text</type><htmlText>Example</htmlText></newValue></Object></Array></Message></root>""")
        p = subprocess.Popen(
            [args.binary, "serve", "--data-dir", str(root / "data"), "--ffmpeg", args.ffmpeg],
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
            assert {"prepare_lecture", "transcribe_lecture", "get_status", "get_lecture_content", "get_whiteboard", "get_visual", "get_slide", "get_exam_note_template"} <= tools
            result = json.loads(call("prepare_lecture", {"input": fixture, "skip_transcript": True})[0]["text"])
            assert result["state"] == "running"
            lecture_id = result["id"]
            deadline = time.monotonic() + 600
            while time.monotonic() < deadline:
                status = json.loads(call("get_status", {"id": lecture_id})[0]["text"])
                if status["state"] != "running":
                    break
                time.sleep(1)
            assert status["state"] == "partial", status
            assert status["summary"]["board_snapshots"] > 0
            content = json.loads(call("get_lecture_content", {"id": lecture_id, "start_ms": 0})[0]["text"])
            assert "boards" in content
            board = call("get_whiteboard", {"id": lecture_id, "index": 0})
            assert any(item["type"] == "image" and item["mimeType"] == "image/png" for item in board)
            assert "Professor" in call("get_exam_note_template", {})[0]["text"]
            print("PASS: stdio initialize, tools/list, prepare/status, content/image, exam template")
        finally:
            p.terminate()
            p.wait(timeout=10)

if __name__ == "__main__":
    main()
