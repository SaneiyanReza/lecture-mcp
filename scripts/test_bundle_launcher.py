"""Native MCPB launcher contract using a synthetic board-only fixture.

No model downloads, no classroom data, no actual desktop-host installation.
"""
import argparse
import json
import pathlib
import shutil
import subprocess
import tempfile
import zipfile
from acceptance_lecture import Client

ROOT=pathlib.Path(__file__).resolve().parents[1]
def main():
    parser=argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--binary",required=True)
    parser.add_argument("--node",default="node")
    args=parser.parse_args()
    binary=pathlib.Path(args.binary).resolve()
    platform,arch=subprocess.check_output([args.node,"-p","process.platform+' '+process.arch"],text=True).split()
    go_os={"win32":"windows","darwin":"darwin","linux":"linux"}[platform]
    go_arch={"x64":"amd64","arm64":"arm64"}[arch]
    if go_os=="windows" and go_arch!="amd64":
        raise RuntimeError("native Windows ARM64 bundle is not advertised")
    name=f"lecture-mcp-{go_os}-{go_arch}"+(".exe" if go_os=="windows" else "")
    with tempfile.TemporaryDirectory(prefix="lecture-mcpb-test-") as name_dir:
        root=pathlib.Path(name_dir)
        server=root/"bundle with spaces"/"server"
        server.mkdir(parents=True)
        shutil.copy2(ROOT/"packaging/mcpb/launcher.cjs",server/"launcher.cjs")
        shutil.copy2(binary,server/name)
        fixture=root/"synthetic.zip"
        with zipfile.ZipFile(fixture,"w") as z:
            z.writestr("ftcontent1.xml",'<root><Message time="1000"><String>set_WB_So_0</String><Array><Object><code>change</code><name>1</name><newValue><type>text</type><htmlText>Bundle fixture</htmlText></newValue></Object></Array></Message></root>')
        data=root/"private study data"
        c=Client([args.node,str(server/"launcher.cjs"),"--data-dir",str(data),"--ffmpeg","ffmpeg","--uv","nonexistent-uv","--allow-whisper-downloads","false"])
        try:
            v=c.rpc("initialize",{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"native-bundle","version":"1"}})
            c.rpc("notifications/initialized",notify=True)
            tools={t["name"] for t in c.rpc("tools/list",{})["tools"]}
            assert {"prepare_lecture","get_status","get_lecture_content","get_exam_note_template"}<=tools
            job=c.wait(c.call("prepare_lecture",{"input":str(fixture),"skip_transcript":True}))
            assert job["state"]=="partial" and job["summary"]["board_snapshots"]>0
            assert job["summary"]["transcript_segments"]==0 and not (data/"engines").exists()
            print("PASS: native bundle launcher, stdio, path spaces, synthetic board evidence, no setup/download")
        finally:
            c.p.stdin.close()
            c.p.wait(timeout=20)
            assert c.p.returncode==0
if __name__=="__main__":
    main()
