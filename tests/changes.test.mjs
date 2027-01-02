// 版の番号、変更履歴、書き忘れの検査（plugins/release.mjs、plugins/built.mjs、tests/changes.mjs）を、架空のリポジトリで確かめる。
import assert from 'node:assert/strict'
import {execFileSync} from 'node:child_process'
import {mkdirSync,mkdtempSync,readFileSync,rmSync,writeFileSync} from 'node:fs'
import {tmpdir} from 'node:os'
import {dirname,join} from 'node:path'
import test from 'node:test'
import {undo} from '../plugins/built.mjs'
import {next} from '../plugins/release.mjs'
import {changes,pending} from '../web/page/changes.mjs'
import {wrong} from './changes.mjs'

const LOG='# 変更履歴\n\n## 1.2.3 - 2026-01-30\n\n### 追加\n\n- 貸出の履歴 <!-- 4 -->\n',PLUGIN='plugins/jamlow/',APP=PLUGIN+'skills/jamlow/scripts/jamlow',mcp=(command,tools)=>JSON.stringify({mcpServers:{jamlow:{command,toolListing:tools}}})
/** A library with one version, and a branch of it. */
function library(t){const root=mkdtempSync(join(tmpdir(),'library-'));t.after(()=>rmSync(root,{recursive:true,force:true}))
 const git=(...a)=>execFileSync('git',['-c','user.name=t','-c','user.email=t@example.com',...a],{cwd:root,encoding:'utf8'}).trim(),put=(f,s)=>{mkdirSync(dirname(join(root,f)),{recursive:true});writeFileSync(join(root,f),s)},commit=()=>{git('add','-A');git('commit','-qm','変更');return git('rev-parse','HEAD')}
 git('init','-q');put('CHANGELOG.md',LOG);put('changes/README.md','書き方');for(const f of[PLUGIN+'plugin.json',PLUGIN+'.claude-plugin/plugin.json'])put(f,JSON.stringify({version:'1.2.3',description:'図書館'}));put(PLUGIN+'.mcp.json',mcp('app',['貸出']));put(APP,'1');put('internal/books.go','1');put(PLUGIN+'skills/jamlow/SKILL.md','1')
 return{root,put,commit,from:commit(),read:f=>readFileSync(join(root,f),'utf8')}}
const NOTE='### 修正\n\n- 返却日の誤り\n',said=(l,from)=>wrong(l.root,from,'claude/returns').bad.join('\n')

test('追加か変更は2番目、修正だけは3番目の数字を増やし、種類の順に並べる',()=>{
 const list=[{kind:'修正',text:'返却日の誤り',art:1},{kind:'追加',text:'予約',art:4}],r=next('1.2.3',LOG,list,'2026-01-31')
 assert.equal(r.version,'1.3.0');assert.match(r.text,/^# 変更履歴\n\n## 1\.3\.0 - 2026-01-31\n\n### 追加\n\n- 予約 <!-- 4 -->\n\n### 修正\n\n- 返却日の誤り <!-- 1 -->\n\n## 1\.2\.3 /)
 assert.deepEqual(changes(r.text).bad,[]);assert.equal(next('1.2.3',LOG,[list[0]],'2026-01-31').version,'1.2.4')})
test('変更内容のファイルの誤りを、場所と一緒に示す',t=>{const l=library(t)
 l.put('changes/a.md','## 1.3.0 - 2026-01-31\n- 予約\n説明\n### 新機能\n');l.put('changes/b.md','### 追加\n');l.put('changes/c.txt','メモ')
 const {bad,files}=pending(l.root);assert.deepEqual(files,['changes/a.md','changes/b.md']);for(const s of['changes/a.md:1 版の番号','changes/a.md:2 ','changes/a.md:3 1件を1行','changes/a.md:4 種類','changes/b.md に変更内容がない'])assert.ok(bad.some(b=>b.startsWith(s)),s+'\n'+bad.join('\n'))})
test('プラグインの手順かソースを変更し、変更内容のファイルがなければ、場所を示して不合格にする',t=>{const l=library(t)
 l.put(PLUGIN+'skills/jamlow/SKILL.md','2');l.commit();assert.match(said(l,l.from),/changes\/returns\.md を追加/)
 l.put('changes/returns.md',NOTE);l.commit();assert.equal(said(l,l.from),'')
 const d=library(t);d.put(PLUGIN+'plugin.json',JSON.stringify({version:'1.2.3',description:'市の図書館'}));d.commit();assert.match(said(d,d.from),/changes\/returns\.md を追加/)})
test('ソースの変更は、配布する内容が変わるときだけ、変更内容を求める',t=>{const l=library(t)
 l.put('internal/books.go','2');l.commit();assert.equal(said(l,l.from),'');l.put(APP,'2');assert.match(said(l,l.from),/changes\/returns\.md を追加/);l.put('changes/returns.md',NOTE);execFileSync('git',['checkout','-q','--',APP],{cwd:l.root});l.commit();l.put(APP,'2');assert.equal(said(l,l.from),'')})
test('PRで版か配布ファイルを変更すると不合格になり、--undo で元に戻る',t=>{const l=library(t)
 l.put('changes/returns.md',NOTE);l.put(APP,'2');l.put(PLUGIN+'plugin.json',JSON.stringify({version:'1.2.4',description:'市の図書館'}));l.put(PLUGIN+'.mcp.json',mcp('app2',['貸出','返却']));l.put('CHANGELOG.md',next('1.2.3',LOG,[{kind:'修正',text:'返却日の誤り',art:1}],'2026-01-31').text);l.commit()
 const s=said(l,l.from);for(const f of[APP,PLUGIN+'plugin.json',PLUGIN+'.mcp.json','CHANGELOG.md'])assert.ok(s.includes(`${f} は、マージの後に`),f+'\n'+s)
 assert.equal(undo(l.root,l.from).length,4);l.commit();assert.equal(said(l,l.from),'');assert.deepEqual(JSON.parse(l.read(PLUGIN+'plugin.json')),{version:'1.2.3',description:'市の図書館'});assert.deepEqual(JSON.parse(l.read(PLUGIN+'.mcp.json')).mcpServers.jamlow,{command:'app2',toolListing:['貸出']})})
test('版になった後は、配布ファイルがソースと一致しなければ不合格にする',t=>{const l=library(t)
 assert.equal(said(l),'');l.put(APP,'2');assert.match(said(l),/ソースから作成したファイルと異なる/);l.put('changes/returns.md',NOTE);assert.equal(said(l),'')})
