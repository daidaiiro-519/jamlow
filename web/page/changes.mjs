// Reads CHANGELOG.md, the only place where the changes of a version are written: for the page (vite.config.mjs), for the plugin (plugins/build.mjs) and for the check (tests/changes.mjs). The changes that have no version yet are the files in changes/ (plugins/release.mjs).
import {existsSync,readdirSync,readFileSync} from 'node:fs'
import {join} from 'node:path'
const ROOT=join(import.meta.dirname,'../..'),FILE=join(ROOT,'CHANGELOG.md')
export const KINDS=['追加','変更','修正']
/** What the files in changes/ say, in the order of their names, and what is wrong with them. */
export function pending(root=ROOT){const dir=join(root,'changes'),files=(existsSync(dir)?readdirSync(dir):[]).filter(f=>f!=='README.md').sort(),list=[],bad=[]
 for(const f of files){const name='changes/'+f;if(!f.endsWith('.md')){bad.push(`${name} 拡張子を .md にする`);continue}const r=changes(readFileSync(join(dir,f),'utf8'),name);list.push(...r.list[0].list);bad.push(...r.bad)}
 return{files:files.map(f=>'changes/'+f),list,bad}}
/** The versions as they are written, and what is wrong with them. With the name of one file of changes/, the changes alone, without a version. A date counts as noon in Japan, so that every place shows the same day. */
export function changes(text=readFileSync(FILE,'utf8'),one=''){
 const at1=one||'CHANGELOG.md',list=one?[{list:[]}]:[],bad=[];let kind=''
 for(const [n,line] of text.replace(/<!--[^>]*?書き方[\s\S]*?-->/,m=>m.replace(/[^\n]/g,'')).split('\n').entries()){const wrong=why=>bad.push(`${at1}:${n+1} ${why}`)
  if(line.startsWith('## ')){if(one){wrong('版の番号は書かない。マージの後に自動で決まる');continue}const m=/^## (\d+\.\d+\.\d+) - (\d{4}-\d\d-\d\d)$/.exec(line),at=m&&Date.parse(m[2]+'T12:00:00+09:00');kind='';if(!at){wrong('見出しは「## 0.0.0 - 2026-01-31」の形式で書く');continue}
   if(list.length&&newer(m[1],list.at(-1).version)>=0)wrong(`${m[1]} を、新しい順の位置に移動する`)
   list.push({version:m[1],at,list:[]})}
  else if(line.startsWith('### ')){kind=line.slice(4);if(!KINDS.includes(kind))wrong(`種類は、${KINDS.join('、')}のどれかにする`)}
  else if(line.startsWith('- ')){const m=/^- (.+?)(?: <!-- (\d+) -->)?$/.exec(line);if(!m)wrong('「- 変更内容」の形式で書く');else if(!list.length||!kind)wrong(one?'「### 追加」「### 変更」「### 修正」のどれかの下に書く':'バージョンと種類の見出しの下に書く');else{if([...m[1]].length>40)wrong('40文字以内にする');list.at(-1).list.push({kind,text:m[1],art:+(m[2]??1)})}}
  else if(one&&line.trim())wrong('1件を1行にし、「- 」で始める')}
 for(const v of list)if(!v.list.length)bad.push(one?`${one} に変更内容がない`:`CHANGELOG.md ${v.version} の変更内容がない`)
 return{list,bad}
}
const newer=(a,b)=>{const[x,y]=[a,b].map(v=>v.split('.').map(Number));for(let i=0;i<3;i++)if(x[i]!==y[i])return x[i]-y[i];return 0}
