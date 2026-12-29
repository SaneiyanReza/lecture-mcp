'use strict';
const test=require('node:test');
const assert=require('node:assert/strict');
const path=require('node:path');
const {buildArgs,binaries}=require('./launcher.cjs');
const dir=path.resolve('private path with space');
const args=['--data-dir',dir,'--ffmpeg','ffmpeg','--uv','uv','--allow-whisper-downloads','false'];
test('offline-by-default uses verified setup and preserves path spaces',()=>{
 const out=buildArgs(args,process.execPath);assert.equal(out[0],'serve');assert.equal(out[2],dir);
 assert.ok(out.includes('--use-tinyasr-setup'));assert.ok(out.includes('--asr-offline'));
 assert.ok(out.includes(process.execPath));
});
test('explicit opt-in permits Whisper downloads, rejects malformed config',()=>{
 const online=[...args];online[7]='true';assert.ok(!buildArgs(online,process.execPath).includes('--asr-offline'));
 const bad=[...args];bad[7]='unresolved_placeholder';assert.throws(()=>buildArgs(bad,process.execPath));
 assert.throws(()=>buildArgs(['--data-dir','relative'],process.execPath));
 assert.equal(Object.keys(binaries).length,5);
});
