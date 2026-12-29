"""Real offline acceptance for multilingual setup with pinned local public assets.
No class or model downloads, settings changes, or private fixtures. Run from source.
"""
import argparse,json,pathlib,subprocess,tempfile,tomllib

def main():
 p=argparse.ArgumentParser(description=__doc__);p.add_argument('--binary',required=True);p.add_argument('--assets-dir',required=True);p.add_argument('--runner-dir',default='integrations/tinyasr-multilingual');a=p.parse_args();exe=str(pathlib.Path(a.binary).resolve());assets=str(pathlib.Path(a.assets_dir).resolve());runner=str(pathlib.Path(a.runner_dir).resolve());
 with tempfile.TemporaryDirectory(prefix='lecture-multi-') as tmp:
  data=pathlib.Path(tmp)/'study data with spaces';base=['setup','tinyasr','--multilingual','--language','fa,en','--data-dir',str(data),'--offline','--assets-dir',assets,'--runner-dir',runner]
  def run(args,success=True):
   r=subprocess.run([exe,*args],text=True,capture_output=True,timeout=180);assert (r.returncode==0)==success,r.stderr;return r.stdout
  plan=json.loads(run(base));assert plan['action']=='plan_only' and len(plan['packs'])==2 and not data.exists()
  run(base+['--language','zz-invalid','--yes'],False);assert not data.exists()
  run(base+['--client','unknown','--yes'],False);assert not data.exists()
  run(base+['--node',str(data/'nowhere'),'--yes'],False);assert not data.exists()
  cfg=json.loads(run(base+['--client','cursor','--yes']))['mcpServers']['lecture-mcp'];args=cfg['args'];assert '--prefer-external-auto' in args and '--asr-offline' in args
  profile=pathlib.Path(args[args.index('--asr-model')+1]);assert (profile/'runtime'/'UPSTREAM-LICENSE').is_file();assert (profile/'runtime'/'runner.cjs').is_file();assert (profile/'packs'/'fa'/'fa.tzf.gz').is_file();assert (profile/'packs'/'en-ru-uk'/'en-ru-uk.tzf.gz').is_file()
  cfg2=tomllib.loads(run(base+['--client','codex','--yes']))['mcp_servers']['lecture-mcp'];assert cfg==cfg2
  run(base+['--language','es','--client','claude','--yes']);assert (profile/'packs'/'en-es-it-pt'/'en-es-it-pt.tzf.gz').is_file()
  # Existing runtime and packs must remain if one pack is corrupted or missing.
  pack=profile/'packs'/'fa'/'fa.tzf.gz';pack.write_bytes(b'corrupt');run(base+['--yes'],False);assert pack.read_bytes()==b'corrupt';assert (profile/'packs'/'en-ru-uk'/'en-ru-uk.tzf.gz').is_file()
  print('PASS: plan-only, invalid inputs, profile paths with spaces, actual offline setup/ASR+LID self-tests, idempotent configs, incremental pack setup, tamper rejection')
if __name__=='__main__':main()
