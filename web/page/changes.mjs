// Reads CHANGELOG.md, the only place where the changes of a version are written: for the page (vite.config.mjs), for the plugin (plugins/build.mjs) and for the check (tests/changes.mjs).
import {readFileSync} from 'node:fs'
import {join} from 'node:path'
const FILE=join(import.meta.dirname,'../../CHANGELOG.md'),KINDS=['追加','変更','修正']
/** The versions as they are written, and what is wrong with them. A date counts as noon in Japan, so that every place shows the same day. */
export function changes(text=readFileSync(FILE,'utf8')){
 const list=[],bad=[];let kind=''
 for(const [n,line] of text.replace(/<!--[^>]*?書き方[\s\S]*?-->/,m=>m.replace(/[^\n]/g,'')).split('\n').entries()){const wrong=why=>bad.push(`CHANGELOG.md:${n+1} ${why}`)
  if(line.startsWith('## ')){const m=/^## (\d+\.\d+\.\d+) - (\d{4}-\d\d-\d\d)$/.exec(line),at=m&&Date.parse(m[2]+'T12:00:00+09:00');kind='';if(!at){wrong('見出しは「## 0.0.0 - 2026-01-31」の形式で書く');continue}
   if(list.length&&newer(m[1],list.at(-1).version)>=0)wrong(`${m[1]} を、新しい順の位置に移動する`)
   list.push({version:m[1],at,list:[]})}
  else if(line.startsWith('### ')){kind=line.slice(4);if(!KINDS.includes(kind))wrong(`種類は、${KINDS.join('、')}のどれかにする`)}
  else if(line.startsWith('- ')){const m=/^- (.+?)(?: <!-- (\d+) -->)?$/.exec(line);if(!list.length||!kind)wrong('バージョンと種類の見出しの下に書く');else{if([...m[1]].length>40)wrong('40文字以内にする');list.at(-1).list.push({kind,text:m[1],art:+(m[2]??1)})}}}
 for(const v of list)if(!v.list.length)bad.push(`CHANGELOG.md ${v.version} の変更内容がない`)
 return{list,bad}
}
const newer=(a,b)=>{const[x,y]=[a,b].map(v=>v.split('.').map(Number));for(let i=0;i<3;i++)if(x[i]!==y[i])return x[i]-y[i];return 0}
