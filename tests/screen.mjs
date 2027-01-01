// 配布する画面の検査（scripts/screen.mjs）が、わざと崩した画面の崩れを見つけ、崩れのない画面では何も見つけないことを確かめる。
import {execFile} from 'node:child_process'
import {existsSync,mkdtempSync,readFileSync,rmSync} from 'node:fs'
import {createRequire} from 'node:module'
import {tmpdir} from 'node:os'
import {dirname,join} from 'node:path'
import {pathToFileURL} from 'node:url'
const root=join(import.meta.dirname,'..'),tool=join(root,'plugins/jamlow/skills/jamlow/scripts/screen.mjs'),at=n=>join(root,'tests/data/screens',n+'.html'),out=mkdtempSync(join(tmpdir(),'screen-')),bad=[]
const modules=dirname(dirname(createRequire(join(root,'web/page/package.json')).resolve('playwright/package.json')))
const run=(args,env={NODE_PATH:modules})=>new Promise(done=>execFile(process.execPath,[tool,...args],{cwd:out,env:{...process.env,...env}},(e,s)=>done({code:e?.code??0,s})))
const ok=(name,v,r)=>{if(!v)bad.push(`理由：${name}\n${r.s}`)}
const sheet=join(out,'並べた画像.webp'),[broken,wide,fine,none]=await Promise.all([run([`本の検索=${at('broken')}`]),run([`履歴=${at('broken')} >> .ask`,'--wide','390']),run([`本の検索=${at('search')}`,`予約の順番=${at('search')} >> .ask`,'--beside',`ホーム=${at('home')}`,'--beside',`本の詳細=${at('detail')}`,'--sheet',sheet]),run([`本の検索=${at('none')}`])]),LAYOUT=pathToFileURL(at('layout')).href,[even,grown,frames,pictures,twice,kept,narrow]=await Promise.all([run([`図書館=${LAYOUT}`,'--devices',join(out,'端末.webp')]),...['grown','frames','pictures','twice'].map(n=>run([`図書館=${LAYOUT}?${n}`])),run([`図書館=${LAYOUT}?grown`,...['way','shelf'].map(n=>['--meant',`div.top div.card svg.${n}=絵を主役にする案のため（幅=広い）`]).flat()]),run([`図書館=${LAYOUT}?grown`,'--wide','320,390'])]),[now,odd]=await Promise.all([run(['--now',`search=${at('search')}`,'--now',`ask=${at('search')} >> .ask`,'--id','P-12','--into',join(out,'画像')]),run(['--now',`検索=${at('search')}`,'--id','P-12','--into',out])])
ok('文字のはみ出しと、下の枠に接したボタンを見つけない',broken.code===1&&/崩れ2件/.test(broken.s)&&/文字のはみ出し「予約の順番を確認する」/.test(broken.s)&&/ボタンの間隔「予約の順番を確認する」.*0px/.test(broken.s),broken)
ok('押した後の画面の、横スクロールを見つけない',wide.code===1&&/横スクロール（div\.wide/.test(wide.s),wide)
ok('崩れのない画面を、崩れと判定した',fine.code===0&&(fine.s.match(/崩れ0件/g)??[]).length===4,fine)
ok('ほかの画面と並べた画像がない',existsSync(sheet)&&/^data:image\/webp;base64,/.test(JSON.parse(readFileSync(sheet.replace(/webp$/,'json'),'utf8')).beside),fine)
ok('端末ごとの配置に崩れのない画面を、崩れと判定した',even.code===0&&/PCで、配置の崩れ0件/.test(even.s),even)
ok('4つの端末の画像がない',/^data:image\/webp;base64,/.test(JSON.parse(readFileSync(join(out,'端末.json'),'utf8')).devices),even)
ok('iPadで広がる絵を見つけない',grown.code===1&&/絵の広がり（div\.top div\.card svg\.way）iPad縦で70px→\d+px（[23]\.\d倍）/.test(grown.s),grown)
ok('横に並ぶ枠の、上の端のずれを見つけない',frames.code===1&&/配置の崩れ1件/.test(frames.s)&&/横の並びのずれ（main div\.top div\.card「夏の読書」 と main div\.top div\.card「借りている本」）iPad横で上の端が18px、PCで上の端が18px/.test(frames.s),frames)
ok('横に並ぶ絵の、高さのずれを見つけない',pictures.code===1&&/横の並びのずれ（div\.top div\.card svg\.way と div\.top div\.card svg\.shelf）iPad横で/.test(pictures.s),pictures)
ok('別の場所の、同じ大きさのずれを見つけない',twice.code===1&&/配置の崩れ2件/.test(twice.s)&&/「夏の読書」.*18px/.test(twice.s)&&/「次に読む本」.*18px/.test(twice.s),twice)
ok('採用した案どおりの配置を、理由と一緒に合格にしない',kept.code===0&&/採用した案どおり（div\.top div\.card svg\.way）.*理由：絵を主役にする案のため（幅=広い）/.test(kept.s),kept)
ok('幅の狭い完成イメージで、端末ごとの配置を検査した',narrow.code===0&&!/配置/.test(narrow.s),narrow)
ok('ない画面を、検査済みにした',none.code===2&&!/崩れ0件/.test(none.s),none)
const shown=n=>{const f=join(out,'画像','P-12-'+n+'.json');return existsSync(f)?JSON.parse(readFileSync(f,'utf8')):{}},webp=/^data:image\/webp;base64,/
ok('今の画面の画像を、モバイルとPCの大きさで保存しない',now.code===0&&['search','ask'].every(n=>shown(n).at>0&&shown(n).screen===n&&webp.test(shown(n).mobile)&&webp.test(shown(n).pc)),now)
ok('保存できない名前の画面を撮った',odd.code===2,odd)
if(process.argv[2]!=='--keep')rmSync(out,{recursive:true});else console.log(out)
if(bad.length){console.log(bad.join('\n'));process.exit(1)}console.log('合格')
