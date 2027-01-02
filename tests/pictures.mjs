// 絵の検査（scripts/pictures.mjs）が、背景と区別できない部品、二重の枠、文字だけの結果を見つけ、はっきり分かれた絵では何も見つけないことを確かめる。
import {execFile} from 'node:child_process'
import {existsSync,mkdtempSync,rmSync,writeFileSync} from 'node:fs'
import {createRequire} from 'node:module'
import {tmpdir} from 'node:os'
import {dirname,join} from 'node:path'
const root=join(import.meta.dirname,'..'),tool=join(root,'plugins/jamlow/skills/jamlow/scripts/pictures.mjs'),out=mkdtempSync(join(tmpdir(),'pictures-')),bad=[]
const modules=dirname(dirname(createRequire(join(root,'web/page/package.json')).resolve('playwright/package.json')))
const scope={change:['予約の状態'],keep:['検索']},item={title:'予約の順番の表示',kind:'product',trouble:'順番が分からない。',rank:'待つ人のため',at:1,art:1,scope},accept=[{name:'順番が分かる',given:'本を予約した',do:'予約を開く',see:'2番目と表示される'},{name:'件数が合う',given:'本を予約した',do:'予約を数える',see:'3件'}]
const plan=(change,picture)=>({ask:'予約の順番を表示するか',trouble:'順番が分からない。',art:1,accept,answers:[{name:'順番の表示',out:'順番を表示する。',said:'順番を表示する。',picture}],change}),screen=s=>({was:'<div class="card" data-scope="予約の状態">予約済み</div>',now:`<div class="card" data-scope="予約の状態">予約の順番：2番目${s}</div>`})
const run=(accept,view)=>({accept,label:'操作',act:'予約を開く',want:['2番目と表示される','3件'][accept],got:['2番目と表示される','3件'][accept],at:1798425600000,by:'開発用の画面',...(view&&{view})}),draw={alt:'予約の順番',draw:{do:'予約を開く',rows:[{name:'予約の順番',art:'person',mark:'ok',state:'2番目'},{name:'3人目の予約',mark:'off',state:'まだ呼ばれない'}]}},words={alt:'予約の件数',panes:[{title:'予約',look:'term',lines:[{t:'3件'}]}]}
const clear='<jam-scene><div class="card">予約の順番：2番目</div></jam-scene>'
const look=async(name,p,runs)=>{const at=join(out,name),f=Object.entries({items:item,plans:p,...(runs&&{runs:{list:runs}})}).map(([c,d])=>{const f=`${at}-${c}.json`;writeFileSync(f,JSON.stringify(d));return`${c}=${f}`});return new Promise(done=>execFile(process.execPath,[tool,'--id','P-12','--into',at,...f],{env:{...process.env,NODE_PATH:modules}},(e,s)=>done({code:e?.code??0,s,at})))}
const ok=(name,v,r)=>{if(!v)bad.push(`理由：${name}\n${r.s}`)}
const[fine,pale,twice,scenes,result]=await Promise.all([look('fine',plan(screen(''),clear)),
 look('pale',plan(screen('<div style="height:16px;border-radius:8px;background:var(--mint)"></div>'),'<jam-scene><div class="card" style="border:0">予約の順番</div><p style="color:var(--sand)">2番目</p></jam-scene>')),
 look('twice',plan(screen(''),'<jam-scene><div style="border:2px solid var(--wire);padding:3px;border-radius:14px;background:var(--white)"><div style="border:2px solid var(--wire);border-radius:12px">2番目</div></div></jam-scene>')),
 look('scenes',plan({scenes:[{name:'予約した本を待つとき',was:{rows:[{name:'借りる人',state:'分からない',art:'person',off:true}]},now:{rows:[{name:'借りる人',state:'2番目',art:'person'}]}},{name:'待つ日数',was:{bar:{n:9,text:'9日'}},now:{bar:{n:2,text:'2日',guess:true}}}]},clear)),
 look('result',plan(screen(''),clear),[run(0,draw),run(1,words)])])
ok('はっきり分かれた絵に、直す所がある',fine.code===0&&(fine.s.match(/直す所0件.*"edge":\d{13}/g)??[]).length===2&&existsSync(join(fine.at,'変更点.png'))&&existsSync(join(fine.at,'案1.png')),fine)
ok('背景に近い色の部品を見つけない',pale.code===1&&/変更点：直す所1件/.test(pale.s)&&/部品「予約の順番」が背景と区別できない（コントラスト比1\.\d/.test(pale.s)&&/文字「2番目」が背景と区別できない/.test(pale.s),pale)
ok('二重の枠を見つけない',twice.code===1&&/「2番目」の枠が二重になっている/.test(twice.s)&&/変更点：直す所0件/.test(twice.s),twice)
ok('値から描いた変更点の絵に、直す所がある',scenes.code===0,scenes)
ok('文字だけの結果を見つけないか、値から描いた結果に直す所がある',result.code===1&&/条件1：直す所0件/.test(result.s)&&/条件2：直す所1件\n\s+文字だけで、絵がない/.test(result.s)&&!/変更点/.test(result.s),result)
if(process.argv[2]!=='--keep')rmSync(out,{recursive:true});else console.log(out)
if(bad.length){console.log(bad.join('\n'));process.exit(1)}console.log('合格')
