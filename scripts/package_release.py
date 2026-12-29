"""Create local, explicit-allowlist portable core archives. No upload or publish."""
import argparse
import hashlib
import os
import pathlib
import subprocess
import tempfile
import zipfile

ROOT=pathlib.Path(__file__).resolve().parents[1]
TARGETS=('windows/amd64','linux/amd64','linux/arm64','darwin/amd64','darwin/arm64')
DOCUMENTS=('LICENSE','THIRD_PARTY.md','README.md','SECURITY.md','CHANGELOG.md','docs/README.fa.md','docs/QUICKSTART.md','docs/TROUBLESHOOTING.md','docs/ASR_RUNNER_PROTOCOL.md','docs/TEST_MATRIX.md','docs/ACCEPTANCE.md','docs/RELEASE_CHECKLIST.md','docs/TINYASR_SETUP.md','docs/MCP_REGISTRY.md','licenses/go-mcp-sdk-MIT.txt','licenses/jsonschema-go-MIT.txt','licenses/uritemplate-BSD.txt','licenses/go-standard-library-BSD.txt')


def main():
    p=argparse.ArgumentParser(description=__doc__);p.add_argument('--out',required=True);p.add_argument('--go',default='go');p.add_argument('--target',action='append',choices=TARGETS);p.add_argument('--version',default='0.1.0-dev');a=p.parse_args()
    if not a.version or len(a.version)>40 or any(c not in 'abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789.-_' for c in a.version):p.error('invalid version label')
    output=pathlib.Path(a.out).resolve();output.mkdir(parents=True,exist_ok=True)
    files=[]
    with tempfile.TemporaryDirectory(prefix='lecture-package-') as name:
        for target in a.target or TARGETS:
            osname,arch=target.split('/');binary='lecture-mcp.exe' if osname=='windows' else 'lecture-mcp';path=pathlib.Path(name)/binary
            env=dict(os.environ,GOOS=osname,GOARCH=arch,CGO_ENABLED='0');subprocess.run([a.go,'build','-trimpath','-ldflags',f'-X main.version={a.version}','-o',str(path),'./cmd/lecture-mcp'],cwd=ROOT,env=env,check=True)
            archive=output/f'lecture-mcp-{a.version}-{osname}-{arch}.zip'
            if archive.exists():raise FileExistsError(f'not overwriting {archive}')
            with zipfile.ZipFile(archive,'x',zipfile.ZIP_DEFLATED) as z:
                # Record Unix executable permissions even for a cross-build produced
                # on Windows, so Linux/macOS users can run the extracted binary.
                if osname == 'windows':
                    z.write(path,binary)
                else:
                    entry=zipfile.ZipInfo.from_file(path,binary)
                    entry.create_system=3
                    entry.external_attr=(0o100755 << 16)
                    z.writestr(entry,path.read_bytes(),compress_type=zipfile.ZIP_DEFLATED)
                for doc in DOCUMENTS:z.write(ROOT/doc,doc)
            with zipfile.ZipFile(archive) as z:
                assert z.testzip() is None
                assert set(z.namelist())=={binary,*DOCUMENTS}
                if osname != 'windows':
                    assert (z.getinfo(binary).external_attr >> 16) & 0o111 == 0o111
            files.append(archive);print(archive.name,archive.stat().st_size,flush=True)
    manifest=output/'SHA256SUMS.txt'
    if manifest.exists():raise FileExistsError(f'not overwriting {manifest}')
    with manifest.open('x',encoding='utf-8',newline='\n') as f:
        for file in files:
            with file.open('rb') as binary:digest=hashlib.file_digest(binary,'sha256').hexdigest()
            f.write(f'{digest}  {file.name}\n')
    print('Local core artifacts only. Not a GitHub release. Model/runtime not bundled.')

if __name__=='__main__':main()
