// docs/STRUCTURE.md の表にある場所だけに、ファイルがあることを検査する。表にない場所のファイルと、ファイルがない場所を表示する。
import {execFileSync} from 'node:child_process'
import {readFileSync} from 'node:fs'
import {join} from 'node:path'
const root=join(import.meta.dirname,'..')
const places=[...readFileSync(join(root,'docs/STRUCTURE.md'),'utf8').matchAll(/^\| `([^`]+)` \|/gm)].map(m=>m[1])
const files=execFileSync('git',['ls-files','-z'],{cwd:root,encoding:'utf8'}).split('\0').filter(Boolean)
const holds=(place,file)=>place.endsWith('/')?file.startsWith(place):file===place
const lost=files.filter(f=>!places.some(p=>holds(p,f))),empty=places.filter(p=>!files.some(f=>holds(p,f)))
for(const f of lost)console.log(`理由：決めた場所以外にファイルがある：${f}`)
for(const p of empty)console.log(`理由：表にある場所に、ファイルがない：${p}`)
if(lost.length||empty.length){console.log('docs/STRUCTURE.md の表を確認し、ファイルを役割の合う場所に移動する。合う場所がないときは、表に場所と役割を追加する。');process.exit(1)}
console.log(`合格。${files.length}件のファイルが、${places.length}か所のどれかにある`)
