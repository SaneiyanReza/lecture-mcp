// SPDX-License-Identifier: MIT
// A dependency-free, local MCPB entrypoint. It never downloads anything.
'use strict';
const fs = require('node:fs');
const path = require('node:path');
const {spawn} = require('node:child_process');

const binaries = Object.freeze({
  'linux-x64':'lecture-mcp-linux-amd64',
  'linux-arm64':'lecture-mcp-linux-arm64',
  'win32-x64':'lecture-mcp-windows-amd64.exe',
  'darwin-x64':'lecture-mcp-darwin-amd64',
  'darwin-arm64':'lecture-mcp-darwin-arm64'
});
function buildArgs(argv, nodePath) {
  const keys=['--data-dir','--ffmpeg','--uv','--allow-whisper-downloads'];
  if(argv.length!==keys.length*2)throw new Error('incomplete bundle configuration');
  const cfg=new Map();
  for(let i=0;i<argv.length;i+=2){
    if(!keys.includes(argv[i])||cfg.has(argv[i])||!argv[i+1])throw new Error('invalid bundle configuration');
    cfg.set(argv[i],argv[i+1]);
  }
  if(!path.isAbsolute(cfg.get('--data-dir')))throw new Error('Select an absolute private lecture data directory.');
  const opt=cfg.get('--allow-whisper-downloads');
  if(opt!=='true'&&opt!=='false')throw new Error('Whisper downloads must be explicitly true or false.');
  const args=['serve','--data-dir',cfg.get('--data-dir'),'--ffmpeg',cfg.get('--ffmpeg'),'--uv',cfg.get('--uv'),'--use-tinyasr-setup','--setup-node',nodePath];
  if(opt!=='true')args.push('--asr-offline');
  return args;
}
function main() {
  const name=binaries[process.platform+'-'+process.arch];
  if(!name)throw new Error('Unsupported bundle platform/architecture; use an official compatible core executable.');
  const exe=path.join(__dirname,name);
  if(!fs.statSync(exe).isFile())throw new Error('Bundled core executable missing.');
  const args=buildArgs(process.argv.slice(2),process.execPath);
  const child=spawn(exe,args,{stdio:'inherit',shell:false,windowsHide:true});
  child.on('error',e=>{console.error('LectureMCP launch failed: '+e.message);process.exitCode=1;});
  child.on('exit',(code,signal)=>{process.exitCode=code===null?1:code;});
  for(const signal of ['SIGINT','SIGTERM'])process.on(signal,()=>{try{child.kill(signal);}catch{}});
}
if(require.main===module){try{main()}catch(e){console.error('LectureMCP bundle: '+e.message);process.exitCode=1;} }
module.exports={buildArgs,binaries};
