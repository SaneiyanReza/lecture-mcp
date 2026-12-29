// SPDX-License-Identifier: GPL-3.0-or-later
// Independent multilingual TinyASR WebAssembly runner. Derived from the separately licensed legacy runner.
'use strict';
const fs = require('node:fs');
const path = require('node:path');
const {performance} = require('node:perf_hooks');
const crypto = require('node:crypto');
const zlib = require('node:zlib');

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

const CATALOG_HASH = '5059b9a46dcfc4a7e37342d274599b6c3dd8ed42b17e8c33d7e081b4b4223ac3';
function verifiedBytes(file, meta, maxOutput=256<<20) {
  const st=fs.lstatSync(file);
  if (!st.isFile() || st.isSymbolicLink() || st.size!==meta.size || st.size>maxOutput) throw new Error('invalid verified artifact size/type: '+path.basename(file));
  const b=fs.readFileSync(file);
  if (crypto.createHash('sha256').update(b).digest('hex')!==meta.sha256) throw new Error('artifact checksum mismatch: '+path.basename(file));
  return file.endsWith('.gz') ? zlib.gunzipSync(b,{maxOutputLength:maxOutput}) : b;
}
function readCatalog(runtime) {
  const b=asBytes(path.join(runtime,'catalog.json'),1<<20);
  if(crypto.createHash('sha256').update(b).digest('hex')!==CATALOG_HASH)throw new Error('catalog checksum mismatch');
  return JSON.parse(b);
}
function resolvePack(catalog, input) {
  let lang=String(input).trim().toLowerCase();
  const aliases={'fa-ir':'fa','nb':'no-bokmål','no':'no-bokmål','nn':'no-nynorsk','zh':'zh-hans','uz':'uz-latn','kmr':'ku-kurmanji','ckb':'ku-sorani','sr-latn':'sr_latn'};
  lang=aliases[lang]||lang;
  const find=l=>catalog.packs.filter(p=>p.languages.some(c=>c.toLowerCase()===l));
  let hits=find(lang);
  // Dedicated Bengali pack is preferred over the older multi-script pack.
  if(lang==='bn')hits=hits.filter(p=>p.file==='bn.tzf.gz');
  if(!hits.length && /^[a-z]{2,3}-[a-z]{2}$/.test(lang)) { lang=lang.split('-')[0]; hits=find(lang); if(lang==='bn')hits=hits.filter(p=>p.file==='bn.tzf.gz'); }
  if(hits.length!==1)throw new Error('unsupported or ambiguous TinyASR spoken language: '+input+'; choose an explicit supported language or Whisper');
  return {pack:hits[0],language:hits[0].languages.find(c=>c.toLowerCase()===lang)};
}
function codedError(code,message,metadata={}) { const e=new Error(message);e.code=code;e.metadata=metadata;return e; }
function chooseLanguage(guesses) {
  const strong=guesses.filter(g=>g.speech>=3 && g.best.p>=0.60 && g.best.p-g.second>=0.20 && g.best.language!=='other');
  if(!strong.length)throw codedError('language_uncertain','spoken language uncertain or insufficient speech; specify the spoken language explicitly');
  if(new Set(strong.map(g=>g.best.language)).size>1)throw codedError('mixed_language','conflicting spoken languages detected; specify the primary spoken language explicitly');
  const best=strong.reduce((a,b)=>a.best.p>b.best.p?a:b);
  return {language:best.best.language,confidence:best.best.p};
}
function detectLanguage(x, runtime, catalog, fd, info) {
  const mem=()=>new Uint8Array(x.memory.buffer), dec=new TextDecoder();
  const put=b=>{const p=x.tinylid_alloc(b.length);if(!p)throw Error('LID allocation failed');mem().set(b,p);return[p,b.length]};
  const free=a=>{if(a)x.tinylid_dealloc(...a)};
  const str=p=>{const b=mem();let end=p;while(end<b.length&&end-p<512&&b[end])end++;if(end>=b.length||end-p>=512)throw Error('bad LID string');return dec.decode(b.subarray(p,end))};
  let h=0, m=null,v=null;const guesses=[];
  try {m=put(verifiedBytes(path.join(runtime,'tinylid.bin.gz'),catalog.common['tinylid.bin.gz'],32<<20));h=x.tinylid_load(...m);free(m);m=null;if(!h)throw Error('TinyLID model could not load');
    v=put(verifiedBytes(path.join(runtime,'silero_vad.onnx.gz'),catalog.common['silero_vad.onnx.gz'],32<<20));if(x.tinylid_set_vad(h,...v)!==0)throw Error('TinyLID VAD setup failed');free(v);v=null;
    const n=x.tinylid_num_languages(h);if(n<2||n>256)throw Error('invalid language count');const names=Array.from({length:n},(_,i)=>str(x.tinylid_language(h,i)));
    // Up to three non-overlapping 30s windows distributed across a lecture. Never buffer the whole lecture.
    const window=30*32000, last=Math.max(0,info.bytes-window);
    const starts=info.bytes<=window?[0]:info.bytes<=window*2?[0,last]:[0,Math.floor(last/4)*2,last];
    for(const start of new Set(starts)){let a=null,o=null,q=null;try{const b=readExact(fd,Math.min(window,info.bytes-start),info.pos+start), floats=Buffer.alloc(b.length*2);for(let i=0;i<b.length/2;i++)floats.writeFloatLE(b.readInt16LE(i*2)/32768,i*4);a=put(floats);o=[x.tinylid_alloc(floats.length),floats.length];if(!o[0])throw Error('LID audio allocation failed');const speech=Number(x.tinylid_speech(h,a[0],b.length/2,o[0]));if(speech<0)throw Error('LID speech extraction failed');if(speech<3*16000)continue;
      q=[x.tinylid_alloc(n*4),n*4];if(!q[0])throw Error('LID probability allocation failed');if(x.tinylid_predict(h,o[0],Math.min(speech,480000),16000,0,q[0])!==0)throw Error('LID inference failed');const probs=new Float32Array(x.memory.buffer,q[0],n).slice();if([...probs].some(p=>!Number.isFinite(p)||p<0||p>1))throw Error('invalid LID probability');const ranked=[...probs].map((p,i)=>({language:names[i],p})).sort((a,b)=>b.p-a.p);guesses.push({speech:speech/16000,best:ranked[0],second:ranked[1].p});
    }finally{free(a);free(o);free(q)}}
    return chooseLanguage(guesses);
  }finally{free(m);free(v);if(h)x.tinylid_free(h)}
}
function main(){const args=flags(process.argv.slice(2)),model=args.get('--model'),input=args.get('--input'),output=args.get('--output'),partial=args.get('--partial-path'),progress=args.get('--progress-path');
  const runtime=path.join(model,'runtime'),catalog=readCatalog(runtime);
  const wasm=new WebAssembly.Module(verifiedBytes(path.join(runtime,'tinyasr.wasm'),catalog.common['tinyasr.wasm'],32<<20));const x=new WebAssembly.Instance(wasm,{env:{now:()=>performance.now()/1000}}).exports;if(x.tinyasr_version()!==10)throw new Error('expected TinyASR WASM API v10');const dec=new TextDecoder(),enc=new TextEncoder();const mem=()=>new Uint8Array(x.memory.buffer);
  function put(b){const p=x.tinyasr_alloc(b.length);if(!p)throw new Error('WASM allocation failed');mem().set(b,p);return [p,b.length]}
  function free(a){if(a)x.tinyasr_dealloc(a[0],a[1]);}
  function str(p){const b=mem();let end=p;while(end<b.length&&end-p<(16<<20)&&b[end]!==0)end++;if(end>=b.length||end-p>=(16<<20))throw new Error('invalid WASM string');return dec.decode(b.subarray(p,end));}
  let m=null,v=null,e=null,l=null,loaded=0,file=0,fd=-1;
  try {fd=fs.openSync(input,'r');const info=wavInfo(fd);let lang=args.get('--language').trim(),confidence=null;if(lang===''||lang.toLowerCase()==='auto'){const d=detectLanguage(x,runtime,catalog,fd,info);lang=d.language;confidence=d.confidence;}
    const selected=resolvePack(catalog,lang),pack=selected.pack;lang=selected.language;const modelPath=path.join(model,'packs',pack.file.slice(0,-7),pack.file);
    const meta={detected_language:lang,language_confidence:confidence,model_pack:pack.file};atomicJSON(progress,{...meta,segments:0,last_end_ms:0});
    if(!fs.existsSync(modelPath))throw codedError('pack_missing','TinyASR language pack not installed ('+lang+'); run setup tinyasr --multilingual with this spoken language and the same data directory (no automatic downloads)',meta);
    m=put(verifiedBytes(modelPath,pack));v=put(verifiedBytes(path.join(runtime,'silero_vad.onnx.gz'),catalog.common['silero_vad.onnx.gz'],32<<20));e=put(new Uint8Array(512));l=put(enc.encode(lang+'\0'));loaded=x.tinyasr_load(m[0],m[1],v[0],v[1],e[0],e[1]);if(!loaded)throw new Error(str(e[0]));free(m);m=null;free(v);v=null;
    const beam=Math.max(1,Math.min(8,Number(process.env.LECTURE_ASR_BEAM)||4));file=x.tinyasr_file_new(loaded,l[0],beam,e[0],e[1]);if(!file)throw new Error(str(e[0]));
    let pos=info.pos,left=info.bytes,nextCheckpoint=20;const segments=[];const checkpoint=()=>{atomicJSON(partial,segments);atomicJSON(progress,{...meta,segments:segments.length,last_end_ms:segments.length?segments[segments.length-1].end_ms:0});};const drain=()=>{let p;while((p=x.tinyasr_file_next(file))!==0){const w=JSON.parse(str(p));if(!Array.isArray(w))throw new Error('invalid word result');appendWords(w,info.duration,segments);}};checkpoint();
    while(left>0){const n=Math.min(left,128000);const b=readExact(fd,n,pos),samples=n/2,ptr=x.tinyasr_alloc(samples*4);if(!ptr)throw new Error('WASM audio allocation failed');try{const arr=new Float32Array(x.memory.buffer,ptr,samples);for(let i=0;i<samples;i++)arr[i]=b.readInt16LE(i*2)/32768;x.tinyasr_file_push(file,ptr,samples);drain();}finally{x.tinyasr_dealloc(ptr,samples*4)}if(segments.length>=nextCheckpoint){checkpoint();nextCheckpoint=segments.length+20;}left-=n;pos+=n;}
    x.tinyasr_file_finish(file);drain();checkpoint();atomicJSON(output,segments);console.error(`TinyASR WASM API 10 language=${lang} pack=${pack.file} segments=${segments.length}`);
  }finally{if(fd>=0)fs.closeSync(fd);if(file)x.tinyasr_file_free(file);if(loaded)x.tinyasr_free(loaded);free(m);free(v);free(e);free(l);}
}
if(require.main===module){try{main()}catch(e){try{const a=flags(process.argv.slice(2));if(['language_uncertain','mixed_language','pack_missing'].includes(e.code))atomicJSON(a.get('--progress-path'),{...e.metadata,error_code:e.code,segments:0,last_end_ms:0});}catch{}console.error('local TinyASR WASM failed: '+e.message);process.exitCode=1;}}
module.exports={flags,wavInfo,appendWords,atomicJSON,readCatalog,resolvePack,chooseLanguage,verifiedBytes};
