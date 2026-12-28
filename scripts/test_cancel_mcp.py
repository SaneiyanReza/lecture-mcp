"""Local synthetic process cancellation/retry test through actual MCP stdio.
No external API or private data. Requires Go and FFmpeg; test runner is local fake ASR.
"""
import argparse
import json
import os
import subprocess
import tempfile
import time
import zipfile
from pathlib import Path
from acceptance_lecture import Client


def until(fn, deadline=15):
    start=time.monotonic()
    while time.monotonic()-start<deadline:
        val=fn()
        if val:return val
        time.sleep(.025)
    raise AssertionError('timeout waiting for expected state')


def main():
    p=argparse.ArgumentParser(description=__doc__);p.add_argument('--binary',required=True);p.add_argument('--ffmpeg',default='ffmpeg');p.add_argument('--go',default='go');a=p.parse_args()
    with tempfile.TemporaryDirectory(prefix='lecture-cancel-test-') as name:
        root=Path(name); model=root/'model'; model.mkdir();(model/'fixture-mode').write_text('slow');runner=root/('fake.exe' if os.name=='nt' else 'fake')
        subprocess.run([a.go,'test','-c','-o',str(runner),'./internal/lecture'],check=True)
        tone=root/'cameraVoip_0_1.flv';subprocess.run([a.ffmpeg,'-nostdin','-v','error','-f','lavfi','-i','sine=frequency=300:duration=2','-c:a','libmp3lame','-f','flv',str(tone)],check=True)
        fixture=root/'fixture.zip'
        with zipfile.ZipFile(fixture,'w') as z:
            z.write(tone,tone.name)
            z.writestr('mainstream.xml','<root><Message time="0"><String>streamAdded</String><Object><streamName>cameraVoip_0_1</streamName><startTime>0</startTime></Object></Message><Message time="240000"/></root>')
            z.writestr('ftcontent1.xml','<root><Message time="1000"><String>set_WB_So_0</String><Array><Object><code>change</code><name>1</name><newValue><type>text</type><htmlText>Test cancellation</htmlText></newValue></Object></Array></Message></root>')
        command=[str(Path(a.binary).resolve()),'serve','--data-dir',str(root/'data'),'--ffmpeg',a.ffmpeg,'--asr-runner',str(runner),'--asr-model',str(model),'--uv','nonexistent-uv']
        def start_client():
            c=Client(command);c.rpc('initialize',{'protocolVersion':'2025-06-18','capabilities':{},'clientInfo':{'name':'cancel-test','version':'1'}});c.rpc('notifications/initialized',notify=True);return c
        c=start_client()
        try:
            j=c.wait(c.call('prepare_lecture',{'input':str(fixture),'skip_transcript':True}));assert j['state']=='partial';id=j['id'];d=Path(j['summary']['directory'])
            # Start a real asynchronous FFmpeg preview on a four-minute synthetic timeline.
            args={'id':id,'format':'mp4','mode':'preview'};job=c.call('start_export',args);assert job['state']=='running';same=c.call('start_export',args);assert same['job_id']==job['job_id']
            jid=job['job_id'];until(lambda:list(d.glob('.video-preview-*')))
            status=c.call('cancel_export',{'job_id':jid});assert status['state'] in ('cancelling','cancelled')
            def export_terminal():
                s=c.call('get_export_status',{'job_id':jid});return s if s['state'] not in ('running','cancelling') else None
            status=until(export_terminal);assert status['state']=='cancelled' and 'output' not in status,status;assert not (d/'lecture-evidence-preview.mp4').exists();assert not list(d.glob('.video-preview-*'))
            print('PASS: real async FFmpeg preview, duplicate active job, cancel, no partial artifact',flush=True)
            # Same original evidence survives; MP3 retry and decoded output.
            job=c.call('start_export',{'id':id,'format':'mp3'});jid=job['job_id'];status=until(export_terminal,30);assert status['state']=='complete';mp3=status['output']['path'];subprocess.run([a.ffmpeg,'-nostdin','-v','error','-i',mp3,'-f','null','-'],check=True)
            # Force cancellation of a deliberately slow, separate ASR subprocess.
            j=c.call('transcribe_lecture',{'id':id,'language':'fa'});assert j['state']=='running';until(lambda:list(d.glob('.asr-attempt-*')))
            c.call('cancel_lecture',{'id':id})
            def lecture_terminal():
                s=c.call('get_status',{'id':id});return s if s['state'] not in ('running','cancelling') else None
            status=until(lecture_terminal);assert status['state']=='cancelled',status;assert not list(d.glob('.asr-attempt-*'))
            (model/'fixture-mode').write_text('success');j=c.wait(c.call('transcribe_lecture',{'id':id,'language':'fa'}));assert j['state']=='complete' and j['summary']['transcript_segments']==1,j
            print('PASS: actual cancellation of slow runner subprocess; same evidence and successful retry',flush=True)
        finally:c.close()
        # Prior in-memory export job IDs are intentionally not persistent; start again reuses completed artifact.
        c=start_client()
        try:
            job=c.call('start_export',{'id':id,'format':'mp3'});jid=job['job_id'];status=until(export_terminal);assert status['state']=='complete' and status['output']['path']==mp3
            print('PASS: restart and cached finished output, no repeat recognition',flush=True)
        finally:c.close()

if __name__=='__main__':main()
