// SPDX-License-Identifier: GPL-3.0-or-later
// Independent TinyASR WebAssembly runner. Nothing from this package is linked or bundled by the MIT core.
'use strict';
const fs = require('node:fs');
const path = require('node:path');
const {performance} = require('node:perf_hooks');

function flags(argv) {
  const required = ['--input','--output','--partial-path','--progress-path','--model','--language'];
  const a = new Map();
  if (argv.length % 2 !== 0) throw new Error('incomplete flags');
  for(let i=0;i<argv.length;i+=2){if(!required.includes(argv[i])||a.has(argv[i]))throw new Error('unknown or duplicate flag');a.set(argv[i],argv[i+1]);}
  for(const name of required){if(!a.has(name)||!a.get(name))throw new Error('missing '+name);if(name!=='--language'&&!path.isAbsolute(a.get(name)))throw new Error('paths must be absolute');}
  return a;
}
function readExact(fd,n,position=null){const b=Buffer.allocUnsafe(n);let got=0;while(got<n){const k=fs.readSync(fd,b,got,n-got,position===null?null:position+got);if(!k)throw new Error('truncated WAV');got+=k;}return b;}
function wavInfo(fd){let head=readExact(fd,12,0);if(head.toString('ascii',0,4)!=='RIFF'||head.toString('ascii',8,12)!=='WAVE')throw new Error('expected RIFF WAV');let pos=12,valid=false;const size=fs.fstatSync(fd).size;
  for(let i=0;i<64;i++){const h=readExact(fd,8,pos);const tag=h.toString('ascii',0,4),n=h.readUInt32LE(4);pos+=8;if(n>size-pos)throw new Error('truncated WAV chunk');
    if(tag==='fmt '){if(n<16)throw new Error('invalid fmt');const f=readExact(fd,16,pos);if(f.readUInt16LE(0)!==1||f.readUInt16LE(2)!==1||f.readUInt32LE(4)!==16000||f.readUInt16LE(14)!==16)throw new Error('expected 16 kHz mono PCM16');valid=true;}
    if(tag==='data'){if(!valid||n%2||n>12*3600*32000)throw new Error('invalid/too long WAV');return {pos,bytes:n,duration:Math.floor(n*1000/32000)};}
    pos+=n+(n&1);
  }throw new Error('WAV data chunk missing');
}
function atomicJSON(name,data){const tmp=name+'.'+process.pid+'.tmp';fs.writeFileSync(tmp,JSON.stringify(data),{mode:0o600});let error;for(let i=0;i<8;i++){try{fs.renameSync(tmp,name);return;}catch(e){if(!['EBUSY','EACCES','EPERM'].includes(e.code))throw e;error=e;Atomics.wait(new Int32Array(new SharedArrayBuffer(4)),0,0,(i+1)*10);}}try{fs.unlinkSync(tmp)}catch{}throw error;}
function asBytes(p,max){const s=fs.statSync(p);if(!s.isFile()||s.size<1||s.size>max)throw new Error('invalid local model artifact');return fs.readFileSync(p);}
function appendWords(words,duration,out){let current=null,count=0;for(const w of words){if(typeof w.text!=='string'||!w.text.trim()||!Number.isFinite(w.start)||!Number.isFinite(w.end))continue;const start=Math.round(Math.max(0,w.start)*1000),end=Math.min(duration,Math.round(Math.max(0,w.end)*1000));if(end<=start||start>=duration||(out.length&&start<out[out.length-1].start_ms))continue;
  if(current&&(start>current.end_ms+1200||end>current.start_ms+20000||count>=40)){out.push(current);current=null;count=0;}
  if(current){current.text+=(w.join?'':' ')+w.text;current.end_ms=Math.max(current.end_ms,end);}else{current={start_ms:start,end_ms:end,text:w.text};}count++;
 }if(current)out.push(current);}
function main(){const args=flags(process.argv.slice(2)),model=args.get('--model'),input=args.get('--input'),output=args.get('--output'),partial=args.get('--partial-path'),progress=args.get('--progress-path');let lang=args.get('--language').toLowerCase();if(lang==='fa-ir')lang='fa';if(lang!=='fa'&&!fs.existsSync(path.join(model,'model.tzf')))throw new Error('Persian TinyASR setup requires language fa; configure a compatible model.tzf for other languages');if(lang==='auto'||!lang)throw new Error('TinyASR requires explicit spoken language');
  const wasm=new WebAssembly.Module(asBytes(path.join(model,'tinyasr.wasm'),32<<20));const x=new WebAssembly.Instance(wasm,{env:{now:()=>performance.now()/1000}}).exports;if(x.tinyasr_version()!==10)throw new Error('expected TinyASR WASM API v10');const dec=new TextDecoder(),enc=new TextEncoder();const mem=()=>new Uint8Array(x.memory.buffer);
  function put(b){const p=x.tinyasr_alloc(b.length);if(!p)throw new Error('WASM allocation failed');mem().set(b,p);return [p,b.length]}
  function free(a){if(a)x.tinyasr_dealloc(a[0],a[1]);}
  function str(p){const b=mem();let end=p;while(end<b.length&&end-p<(16<<20)&&b[end]!==0)end++;if(end>=b.length||end-p>=(16<<20))throw new Error('invalid WASM string');return dec.decode(b.subarray(p,end));}
  const modelPath=fs.existsSync(path.join(model,'model.tzf'))?path.join(model,'model.tzf'):path.join(model,'fa.tzf');let m=null,v=null,e=null,l=null,loaded=0,file=0,fd=-1;
  try {m=put(asBytes(modelPath,256<<20));v=put(asBytes(path.join(model,'silero_vad.onnx'),32<<20));e=put(new Uint8Array(512));l=put(enc.encode(lang+'\0'));loaded=x.tinyasr_load(m[0],m[1],v[0],v[1],e[0],e[1]);if(!loaded)throw new Error(str(e[0]));free(m);m=null;free(v);v=null;const beam=Math.max(1,Math.min(8,Number(process.env.LECTURE_ASR_BEAM)||4));file=x.tinyasr_file_new(loaded,l[0],beam,e[0],e[1]);if(!file)throw new Error(str(e[0]));
    fd=fs.openSync(input,'r');const info=wavInfo(fd);let pos=info.pos,left=info.bytes,nextCheckpoint=20;const segments=[];const checkpoint=()=>{atomicJSON(partial,segments);atomicJSON(progress,{segments:segments.length,last_end_ms:segments.length?segments[segments.length-1].end_ms:0});};const drain=()=>{let p;while((p=x.tinyasr_file_next(file))!==0){const w=JSON.parse(str(p));if(!Array.isArray(w))throw new Error('invalid word result');appendWords(w,info.duration,segments);}};checkpoint();
    while(left>0){const n=Math.min(left,128000);const b=readExact(fd,n,pos),samples=n/2,ptr=x.tinyasr_alloc(samples*4);if(!ptr)throw new Error('WASM audio allocation failed');try{const arr=new Float32Array(x.memory.buffer,ptr,samples);for(let i=0;i<samples;i++)arr[i]=b.readInt16LE(i*2)/32768;x.tinyasr_file_push(file,ptr,samples);drain();}finally{x.tinyasr_dealloc(ptr,samples*4)}if(segments.length>=nextCheckpoint){checkpoint();nextCheckpoint=segments.length+20;}left-=n;pos+=n;}
    x.tinyasr_file_finish(file);drain();checkpoint();atomicJSON(output,segments);console.error(`TinyASR WASM API 10 segments=${segments.length}`);
  }finally{if(fd>=0)fs.closeSync(fd);if(file)x.tinyasr_file_free(file);if(loaded)x.tinyasr_free(loaded);free(m);free(v);free(e);free(l);}
}
if(require.main===module){try{main()}catch(e){console.error('local TinyASR WASM failed: '+e.message);process.exitCode=1;}}
module.exports={flags,wavInfo,appendWords,atomicJSON};
