'use strict';
const assert=require('node:assert/strict');
const {test}=require('node:test');
const fs=require('node:fs');
const os=require('node:os');
const path=require('node:path');
const crypto=require('node:crypto');
const z=require('node:zlib');
const {readCatalog,resolvePack,chooseLanguage,verifiedBytes}=require('./runner.cjs');
const catalog=readCatalog(__dirname);
test('catalog supports exact language variants and deterministic duplicate choices',()=>{
  assert.equal(resolvePack(catalog,'fa-IR').pack.file,'fa.tzf.gz');
  assert.equal(resolvePack(catalog,'en-US').language,'en');
  assert.equal(resolvePack(catalog,'ar-EG').language,'ar-EG');
  assert.equal(resolvePack(catalog,'zh-Hant').language,'zh-Hant');
  assert.equal(resolvePack(catalog,'nn').language,'no-Nynorsk');
  assert.equal(resolvePack(catalog,'bn').pack.file,'bn.tzf.gz');
  assert.equal(resolvePack(catalog,'ckb').language,'ku-Sorani');
  assert.throws(()=>resolvePack(catalog,'../../bad'),/unsupported/);
  assert.throws(()=>resolvePack(catalog,'unknown'),/unsupported/);
  for(const p of catalog.packs) {
    assert.match(p.file,/^[a-z-]+\.tzf\.gz$/);
    assert.match(p.sha256,/^[a-f0-9]{64}$/);
    assert.ok(p.size>0&&p.size<256<<20);
  }
});
test('LID refuses ambiguous, mixed, silent and low-confidence samples',()=>{
  const g=(language,p,second,speech=10)=>({best:{language,p},second,speech});
  assert.deepEqual(chooseLanguage([g('fa',.91,.02),g('fa',.95,.01)]),{language:'fa',confidence:.95});
  assert.throws(()=>chooseLanguage([]),/uncertain/);
  assert.throws(()=>chooseLanguage([g('en',.4,.3)]),/uncertain/);
  assert.throws(()=>chooseLanguage([g('en',.99,.001,1)]),/uncertain/);
  assert.throws(()=>chooseLanguage([g('other',.99,.001)]),/uncertain/);
  assert.throws(()=>chooseLanguage([g('en',.99,.001),g('fa',.92,.02)]),/conflicting/);
});
test('verified gzip assets reject corruption and bound decompression',t=>{
  const dir=fs.mkdtempSync(path.join(os.tmpdir(),'lecture-multi-test-'));t.after(()=>fs.rmSync(dir,{recursive:true,force:true}));
  const p=path.join(dir,'sample.gz'),plain=Buffer.from('sample verified pack');const data=z.gzipSync(plain);
  const meta={size:data.length,sha256:crypto.createHash('sha256').update(data).digest('hex')};fs.writeFileSync(p,data);
  assert.deepEqual(verifiedBytes(p,meta),plain);
  const bad=Buffer.from(data);bad[5]^=1;fs.writeFileSync(p,bad);assert.throws(()=>verifiedBytes(p,meta),/checksum/);
  const big=z.gzipSync(Buffer.alloc(1024));fs.writeFileSync(p,big);assert.throws(()=>verifiedBytes(p,{size:big.length,sha256:crypto.createHash('sha256').update(big).digest('hex')},64));
});
