// GitHubの検査の時間の読み取り（scripts/checks.mjs）を、偽のGitHubで確かめる。読み取れない環境では、何も書かずに「未計測」と伝える。
import {execFileSync,spawnSync} from 'node:child_process'
import {chmodSync,existsSync,mkdirSync,mkdtempSync,readFileSync,rmSync,writeFileSync} from 'node:fs'
import {tmpdir} from 'node:os'
import {delimiter,dirname,join} from 'node:path'
import test from 'node:test'
import assert from 'node:assert/strict'
const tool=join(import.meta.dirname,'../plugins/jamlow/skills/jamlow/scripts/checks.mjs'),git=dirname(execFileSync(process.platform==='win32'?'where':'which',['git'],{encoding:'utf8'}).split(/\r?\n/)[0])
const commit=(sha,...parents)=>({sha,parents:parents.map(sha=>({sha}))}),run=(name,from,to,conclusion='success')=>({name,status:'completed',conclusion,started_at:`2027-01-02T01:${from}:00Z`,completed_at:`2027-01-02T01:${to}:00Z`})
// The branch took in main, which brought a commit of somebody else's pull request with its own checks.
const GITHUB={'pulls?state=all&head=library%3Asearch&per_page=100&page=1':[{number:7}],'pulls/7':{head:{sha:'c'}},'pulls/7/commits?per_page=100&page=1':[commit('a','x'),commit('other','x'),commit('c','a','other')],
 'commits/a/check-runs?filter=all&per_page=100&page=1':{check_runs:[run('画面',10,20),run('評価',10,10,'skipped')]},'commits/c/check-runs?filter=all&per_page=100&page=1':{check_runs:[run('画面',30,32,'cancelled'),run('画面',33,43)]}}
const at=(origin,gh)=>{const dir=mkdtempSync(join(tmpdir(),'checks-')),bin=join(dir,'bin'),out=join(dir,'out.json');mkdirSync(bin);const g=(...a)=>execFileSync('git',a,{cwd:dir,stdio:'ignore'});g('init','-b','search');if(origin)g('remote','add','origin',origin)
 if(gh){writeFileSync(join(bin,'gh.mjs'),`const D=${JSON.stringify(gh)},k=process.argv[3].replace('repos/library/app/','');if(!(k in D)){console.error('HTTP 404: '+k);process.exit(1)}console.log(JSON.stringify(D[k]))`);writeFileSync(join(bin,'gh'),`#!/bin/sh\nexec "${process.execPath}" "${join(bin,'gh.mjs')}" "$@"\n`);chmodSync(join(bin,'gh'),0o755)}
 // Only git beside the false gh: the real one must not be asked.
 const own=join(dir,'git');mkdirSync(own);if(process.platform!=='win32')execFileSync('ln',['-s',join(git,'git'),join(own,'git')])
 const r=spawnSync(process.execPath,[tool,'--into',out],{cwd:dir,encoding:'utf8',env:{...process.env,PATH:[bin,process.platform==='win32'?git:own,'/bin'].filter(p=>p!=='/bin'||gh).join(delimiter)}}),data=existsSync(out)?JSON.parse(readFileSync(out,'utf8')):null;rmSync(dir,{recursive:true});return{code:r.status,said:r.stdout,data}}
const sh=process.platform==='win32'?{skip:'偽の gh はWindowsで動かない'}:{}
test('ブランチのコミットごとに、動いた検査の時間を書く',sh,()=>{const r=at('https://github.com/library/app.git',GITHUB),t=m=>Date.parse(`2027-01-02T01:${m}:00Z`)
 assert.equal(r.code,0,r.said);assert.deepEqual(r.data,{pulls:[[{merge:false,runs:[{name:'画面',from:t(10),to:t(20),cut:false}]},{merge:true,runs:[{name:'画面',from:t(30),to:t(32),cut:true},{name:'画面',from:t(33),to:t(43),cut:false}]}]]})})
for(const[name,origin,gh,why]of[['GitHubを使わないリポジトリ','https://git.example.com/library/app.git',GITHUB,/GitHubを使っていない/],['リポジトリの保存先がない','',GITHUB,/GitHubを使っていない/],['ghがない','https://github.com/library/app.git',null,/gh がない/],['PRがない','git@github.com:library/app.git',{'pulls?state=all&head=library%3Asearch&per_page=100&page=1':[]},/PRがない/],['結果を読めない','git@github.com:library/app.git',{},/結果を読み取れない（.*404/]])
 test(`${name}：未計測と伝え、何も書かない`,sh,()=>{const r=at(origin,gh);assert.equal(r.code,2,r.said);assert.match(r.said,/^GitHubの検査は未計測：/);assert.match(r.said,why);assert.equal(r.data,null)})
