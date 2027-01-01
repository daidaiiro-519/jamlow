// What the product is made of. It is the product's own, so it lives in the database (`product/structure`), never in this page:
// Claude writes it from the real source, and brings it up to date with every item it builds. `at` is the day it was last compared with the source.
import type {Row,Made,Box,Part,Structure,Inside,Diff,View,Model,Field,Role,Stop as Step} from './format'
import type {Security,Principle} from './format'
export type {Row,Made,Box,Part,Structure,Inside,Diff,View,Model,Field,Role,Step}
/** Something that exists: what it is, what is inside it, and where it can be opened. `version` is the one in use. */
/** left, top, width and height on a picture 360 wide */
/** `box` places it on the picture, `art` is its figure (Figure.svelte), `how` what it does together with which other part. `areas` are frames around what belongs together, `path` the corners of an arrow. `flow` (of the whole) means that the links are the steps of one way, in order. `off` is not connected or not made yet, `open` the screen it is, `person` is not a part but who uses it. */
/** A name may hold a line break for the picture; everywhere else it stands on one line. */
export const flat=(n:string)=>n.replace(/\n/g,'')
// `style` names the kind of architecture, `stack` lists the technology by its use, `patterns` the design patterns and where each is used. Only the product's own structure has them.

/** What one item changed inside the product: `runs/<item>.inside`. `parts` are ids of the structure. */
/** One stop of a way. `art` is a figure (Figure.svelte), `new` means that the item brought it. */
/** The same way before and after the item: columns in order, each holding the stops that stand side by side. `says` puts it in one short line. */
/** Something really seen. `shot` names a cut of the real screen in `shots/<item>` (its size, and `mark`: left, top, width and height in % of what to look at); `panes` hold what the app, the conversation or the files said. */
export const whole=(s?:Structure)=>!!s?.parts?.length&&!!s.links
/** The same in words, for Claude inside the page. */
export const describe=(s?:Structure)=>s?.parts?.filter(p=>!p.person).map(p=>({部分:flat(p.name),役割:p.role,...(p.off&&{状態:p.sub??'未統合'}),...(p.how?.length&&{連携:p.how.map(line)}),...(p.tech?.length&&{技術:p.tech.map(line)}),...(p.made?.length&&{成果物:p.made.map(thing)}),...(p.made?.some(m=>m.data)&&{データの構造:p.made.filter(m=>m.data).map(m=>describeModel(m.data!))})}))
export const thing=(m:Made)=>line(m.version?{...m,name:`${m.name} ${m.version}`}:m)+(m.rows?.length?`：${m.rows.map(line).join('、')}`:'')
/** The kinds of data, with everything the picture and its tables say. */
const describeModel=(m:Model)=>({種類:m.kinds.map(k=>({名前:`${k.name}（${k.path}）`,ID:k.key,関係:k.rel,つなぎ方:k.join,スキーマ:m.tables[k.id]?.map(field)})),中のスキーマ:Object.fromEntries(Object.entries(m.tables).filter(([id])=>!m.kinds.some(k=>k.id===id)).map(([id,l])=>[id,l.map(field)]))})
const field=(f:Field)=>`${f.name} ${f.key}：${f.type}${f.to?` → ${f.to}`:''}${f.of?`（中のスキーマ：${f.of}）`:''}${f.must?'、必須':''}`
const line=(r:Row)=>r.note?`${r.name}（${r.note}）`:r.name
export const describeAll=(s?:Structure)=>s&&{アーキテクチャ:s.style,部分:describe(s),...(s.roles&&{役割:s.roles.map(r=>({名前:r.name,担当:r.places.map(p=>`${p.name}（${p.kind}、${p.of}、${p.auto?'自動で実行':'Claudeが判断'}）：${p.note}`),...(r.join?{重複の内容:r.why,対応:r.join}:{なくした場合:r.why})}))}),...(differs(s).length&&{使用中のプラグインとの不一致:differs(s)}),技術スタック:s.stack?.map(g=>({[g.name]:g.list.map(thing)})),デザインパターン:s.patterns?.map(thing)}
/** Where the picture and the plugins in use don't agree. */
export const differs=(s:Structure)=>(s.areas??[]).flatMap(a=>a.gaps??[])
const way=(f:Step[][])=>f.map(c=>c.map(s=>s.sub?`${s.name}（${s.sub}）`:s.name).join('、')).join(' → ')
export const describeInside=(i?:Inside,kept:Principle[]=[])=>i&&{...(i.diff&&{変更前:`${i.diff.was.says}：${way(i.diff.was.flow)}`,変更後:`${i.diff.now.says}：${way(i.diff.now.flow)}`}),仕組み:i.how.map(line),追加した技術:i.tech.map(line),成果物:i.made.map(thing),原則の確認:checked(i,kept).map(line),...(i.keeps&&{変更しない範囲の確認の結果:i.keeps.map(line)}),...(i.screens&&{画面の確認の結果:[...screened(i).map(line),...(i.devices?[i.devices.alt]:[]),...(i.beside?[i.beside.alt]:[])]})}
/** The screens that were checked before the item was handed over: at which widths, and what was put right. */
export const screened=(i:Inside):Row[]=>(i.screens??[]).flatMap(s=>[{name:s.name,note:`幅${s.wide.join('、')}pxで、崩れ0件${s.fixed?`（${s.fixed}件を修正）`:''}`},...(s.meant??[]).map(m=>({name:m.name,note:`採用した案どおりの配置。${m.note}`}))])
/** What the change does about each principle of the product, under the principle's short name. One that stands only in a document has its own name. */
export const checked=(i:Inside,kept:Principle[]):Row[]=>(i.principles??[]).flatMap(k=>{if(k.name)return[{name:k.name,note:k.how}];const p=kept.find(p=>p.id===k.id);return p?[{name:p.short,note:k.how}]:[]})
/** How much the folded row holds. */
export const counted=(i:Inside,kept:Principle[]):string=>([['仕組み',i.how.length],['確認',checked(i,kept).length+(i.keeps?.length??0)+screened(i).length],['成果物',i.made.length]] as const).filter(r=>r[1]).map(([n,c])=>`${n}${c}件`).join('、')
/** What was not checked, or failed: a place that must not change and has no result, and a result that says 未検証 or 失敗 before its colon. */
export const unchecked=(i:Inside,kept:Principle[],keep:string[]):Row[]=>[...keep.filter(k=>!i.keeps?.some(r=>r.name===k)).map(name=>({name,note:'未検証：変更していないことの確認'})),...[...checked(i,kept),...(i.keeps??[])].filter(r=>/^\s*(未検証|失敗)(\s*[：:]|しました|$)/.test(r.note??''))]
/** The daily check for vulnerabilities, with everything the technology stack shows of it. */
export const describeSecurity=(s?:Security)=>s?{毎日の検査:s.at?'実行中':'準備中',最後の検査:s.at?new Date(s.at).toLocaleString('ja-JP'):undefined,脆弱性のある技術:(s.list??[]).map(v=>`${v.name} ${v.version}：${v.hit?'影響あり':'影響なし'}（${v.why}）。${v.fixed?`修正済みのバージョン：${v.fixed}`:'修正済みのバージョンなし'}${v.check?`。自動検査：${v.check}`:''}${v.merge?'。マージの依頼は送信済み':v.url?'。「マージ」が表示されている':v.hit?'。修正中':''}`)}:{毎日の検査:'未開始'}
