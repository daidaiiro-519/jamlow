// The read model: everything the screens show, and everything Claude inside the page is told, is worked out here from the stored data.
// It only reads. Nothing here writes, sends or refuses; that is command.ts, and neither of the two imports the other.
import {toldOf} from './principles'
import {shape,wholes,type Shaped} from './shape'
import {planOf,pastOf} from './plan'
import {factsOf,matches} from './rules'
import {draftWork,goalWorkName,itemWork,lineOf,stopOf,waitOf,wishWork,type Doing} from './doing'
import {adoptions} from './history'
import {effectOf,measure,sameOf,shares} from './measure'
import {sortOf,goalName,type Cond,type Goal,type Of} from './goal'
import {describe,describeAll,describeSecurity,describeInside,thing,type Structure,type Inside} from './structure'
import type {Update,Remark,Security,Principles,Scenes} from './format'
import {scenesOf} from './scenes'
import {used} from './commit'
import {spentOf,told as toldSpent} from './usage'
import type {Known} from './reply'
import type {StatusName} from './statuses'
import type {Words,Answer,Accept} from './words'
import type {Status,Wish,Entry,Order,Said,Run,Mix} from './send'
export type Kind='product'|'harness'
// Every item is in exactly one of these at any time; the list, the picture on top and the item's own screen all follow it.
export type Stage='wait'|'choose'|'making'|'check'|'done'|'decided'|'out'|'void'
export type Item={id:string;e?:Entry;kind:Kind;title:string;art:number;rank:string;st?:Status;a?:Answer;stage:Stage;reason:string;at:number;unread:boolean}
export type Runs={[id:string]:{list:Run[];inside?:Inside}}
export type Stored={words:{[id:string]:Words};sent:{[id:string]:Status};entries:Entry[];wishes:Wish[];order:Order;runs:Runs;said:Said[];goals:{[k in Of]?:Goal};structures:{[k in Of]?:Structure};scenes?:Scenes;mixes?:Mix[];doing?:{[id:string]:Doing};security?:Security;principles?:Principles;newer?:Update;remarks?:{[id:string]:Remark}}
/** What stands in 採用待ち as one matter: a proposal of Claude, or items the person has put together. */
export type Mixed=Mix&{items:{id:string;title:string;art:number}[];on:boolean}
/** Where the person is looking. It decides only what counts as news. */
export type Talking={id:string;title:string;art:number;news:number}
/** `week` is the start of this week, so that the counts and the date above them always speak of the same one. */
export type At={open:string;kind:Kind;talking:boolean;week:number}
export type Stop=Accept&{i:number;own:boolean}
const GROUPS:StatusName[]=['受け入れ待ち','採用待ち','案の作成待ち','実装中','実装待ち']
const YOURS:Stage[]=['choose','check'], OVER:Stage[]=['out','void']
export const stateOf=(i:{stage:Stage;e?:Entry}):StatusName=>(i.stage==='out'?(i.e?.merged?.kind==='in'?'取り込み済み':'取り下げ'):i.stage==='void'?'無効':{wait:'案の作成待ち',choose:'採用待ち',check:'受け入れ待ち',making:'実装中',done:'完了',decided:'実装待ち'}[i.stage]) as StatusName
export function view(s:Stored,here:At){
 const {words,sent,entries,wishes,order,runs,said,goals,structures}=s, goal=goals[here.kind], structure=structures[here.kind],{open,kind,talking}=here
 const rules=factsOf({words,sent,entries,runs,goals,mixes:s.mixes,wishes})
 const answerOf=(id:string,name?:string)=>planOf(words[id],name)
 const titleOf=(id?:string|null)=>id?words[id]?.ask??entries.find(e=>e.id===id)?.title??id:''
 const logOf=(id:string)=>pastOf(words[id],sent[id])
 const runOf=(id:string,n:number)=>runs[id]?.list?.findLast(r=>r.accept===n)
 // What a check left open. While there is any, the item is still being made: only what has been checked in full is put before the person.
 const leftOf=(id:string)=>(rules.left[id]??[]).map(r=>r.rest||`条件${r.accept+1}の不一致の修正`)
 const list:Item[]=entries.map(e=>{
  const i={id:e.id}, w=words[i.id], base={id:i.id,e,kind:e.kind??'product' as Kind,title:w?.ask??e.title,art:w?.art??e.art??1,rank:order.moved?.includes(i.id)?'手動で設定した優先順位':e.rank??w?.rank??''}
  if(!w)return{...base,st:undefined,a:undefined,stage:(e.merged?'out':'wait') as Stage,reason:'',at:0,unread:false}
  const st=sent[i.id], a=answerOf(i.id,st?.answer)
  let stage:Stage=e.merged?'out':st?.state==='void'?'void':st?.state==='redo'?'wait':!a||st?.state==='open'?(rules.uncompared[i.id]?'wait':'choose'):st?.state==='check'&&!leftOf(i.id).length?'check':st&&st.state!=='done'?(!st.step&&!st.miss?'decided':'making'):'done'
  // A wish about it puts the item back to Claude, until it is answered or taken back.
  if(rules.held[i.id])stage=stage==='choose'?'wait':stage==='check'?'making':stage
  return{...base,st,a,stage,reason:st?.reason||'',at:st?.doneAt??st?.at??0,unread:!!st&&(st.doneAt??0)>(st.seen??0)}
 })
 // 今のプロダクト: what was accepted, by the scene of use. Only the product has one.
 const scenes=scenesOf(s.scenes,list.filter(i=>i.stage==='done'&&i.kind==='product').map(i=>({...i,at:i.st?.doneAt??i.at})),runs)
 const heldBy=(id:string)=>wishes.filter(w=>rules.held[id]?.includes(w.id))
 const item=(id:string)=>list.find(i=>i.id===id)
 const history=adoptions(list.map(i=>({id:i.id,title:i.title,art:i.art,words:words[i.id],st:sent[i.id],state:stateOf(i)})))
 const place=(id:string)=>{const n=order.ids.indexOf(id);return n<0?999:n}
 const mine=list.filter(i=>i.kind===kind).sort((a,b)=>place(a.id)-place(b.id)), at=(...s:Stage[])=>mine.filter(i=>s.includes(i.stage))
 const queue=at('choose','wait'), checks=at('check'), yours=[...checks,...at('choose')], making=at('making'), done=at('done'), decided=at('decided'), over=at(...OVER)
 // Items Claude proposes to decide together, and those that were put together. Once one is adopted alone, or has changed, nothing is left to put together.
 const mixOf=(m:Mix):Mixed|undefined=>{const on=m.kind==='same'?rules.mixes[m.id].merged:m.state==='mixed'
  return m.kind==='same'&&on||rules.mixes[m.id].mixable?{...m,on,items:m.ids.map(i=>({id:i,title:titleOf(i),art:item(i)?.art??1}))}:undefined}
 const mixes=(s.mixes??[]).map(mixOf).filter(m=>!!m), ofKind=(m:Mixed,k:Kind)=>item(m.ids[0])?.kind===k
 const offers=mixes.filter(m=>!m.on&&m.state!=='apart'&&ofKind(m,kind)), joined=mixes.filter(m=>m.on&&m.kind==='near'&&ofKind(m,kind)), inMix=new Set(joined.flatMap(m=>m.ids)), offered=mixes.filter(m=>!m.on&&m.state!=='apart'&&m.id!==open&&m.at>(m.seen??0))
 // Home shows the items under their status, the ones the person can move on first; `lead` stands above them on its own.
 // Work that waits for the person comes before everything else: nothing else moves it on.
 const waits=(i:Item)=>waitOf(i,s.doing??{}), stuck=mine.filter(waits), estimateOf=(id:string)=>rules.estimates[id]
 const lead:Item|undefined=[...stuck,...yours].find(i=>!inMix.has(i.id)), groups=GROUPS.map(name=>({name,items:mine.filter(i=>i!==lead&&!inMix.has(i.id)&&stateOf(i)===name),mixes:name==='採用待ち'?[...joined,...offers]:[]})).filter(g=>g.items.length||g.mixes.length)
 const sorts=groups.find(g=>g.mixes.length||g.items.some(i=>queue.includes(i)))?.name, path=[...done,...making,...decided,...checks,...queue]
 const turns=(k:Kind)=>list.filter(i=>i.kind===k&&(YOURS.includes(i.stage)||waits(i))).length
 const next=[...stuck,...yours,...list.filter(i=>i.kind!==kind&&(YOURS.includes(i.stage)||waits(i)))].find(i=>i.id!==open)
 // An answer built into the page that waits to be seen working.
 const testing=list.filter(i=>i.stage==='making'&&i.a?.works&&(i.st?.step??0)>=2).map(i=>i.id)
 const shaped:Shaped[]=wishes.map(w=>shape(w,entries,Object.fromEntries(list.map(i=>[i.id,{title:i.title,art:i.art,state:stateOf(i)}])))), formed=shaped.filter(w=>w.state==='完了').length
 // An item that was withdrawn or replaced no longer counts towards a condition.
 const forCond=(c:Cond)=>c.items.map(item).filter(i=>!!i&&!OVER.includes(i.stage)).map(i=>({id:i!.id,title:i!.title,art:i!.art,state:stateOf(i!)}))
  // Once every condition is met the person is asked whether the goal is achieved. Nothing but their press makes it so.
 const goalOf=(k:Of)=>{const g=goals[k],{met,ripe}=rules.goals[k]??{met:[],ripe:false},sort=g?sortOf(g):''
  return{kind:k,goal:g,met,ripe,sort,news:sort==='fresh'?(g!.text?'次のゴール案':`${goalName(k)}案`):sort==='add'?'達成条件の追加案':sort==='change'?'ゴールの変更案':ripe?'ゴールの判断':'',fresh:!!g&&!(here.open==='goal'&&here.kind===k)&&(g.next?!g.next.seen:ripe&&!g.seen)}}
 const both=(['product','harness'] as Of[]).map(goalOf), {met,ripe,sort,news:goalNews}=both.find(b=>b.kind===kind)!
 // The item a notice about a wish leads to: the one made from it, else the one it is about.
 const itemOf=(w:Wish)=>{const s=shaped.find(x=>x.id===w.id);return(s?.items.find(i=>i.title===s.title)??s?.items[0])?.id??(w.of&&item(w.of)?w.of:'')}
 // What is new to the person.
 const pending=said.some(s=>!s.reply&&!s.fail), answered=said.filter(s=>s.reply&&!s.shown), back=list.filter(i=>['done','check','decided'].includes(i.stage)).sort((a,b)=>b.at-a.at)
 const arrived=entries.filter(e=>!e.merged&&words[e.id]&&!rules.uncompared[e.id]&&(e.madeAt??0)>(e.seen??0)&&e.id!==open&&!back.some(i=>i.id===e.id))
 const unseen=wishes.filter(w=>!w.seen&&entries.some(e=>e.from?.some(f=>f.wish===w.id))), met1=wishes.filter(w=>(w.doneAt??0)>(w.seen??0)), drafted=both.filter(b=>b.fresh)
 // Wishes that became an item: one notice for each item, unless its plan is news itself or a later notice tells more of it.
 const sorted=[...new Set(unseen.filter(w=>!met1.includes(w)&&!back.some(i=>i.id===itemOf(w)&&(i.unread||i.at>w.at))).map(itemOf))].filter(id=>id&&!arrived.some(e=>e.id===id)).map(id=>item(id)!)
 // The product's own principles, the newest first, and what waits for the person: one, or a set of new ones.
 const kept=s.principles?.list??[], open1=kept.filter(p=>!p.added&&!p.off), set=open1.length>1?open1:[], own={active:kept.filter(p=>p.added&&!p.off).sort((a,b)=>b.added!-a.added!),proposed:open1.length&&!set.length?open1[0]:undefined,set}
 const same=sameOf(s.remarks??{},s.wishes,own.active), effects=Object.fromEntries(own.active.map(p=>[p.id,effectOf(p,same,Math.max(0,...kept.filter(o=>o.with===p.id&&shares(o,p)).map(o=>o.off??0)))]))
 const change=!!own.proposed&&own.active.some(p=>p.id===own.proposed!.with&&shares(p,own.proposed!))
 const count=(own.proposed||set.length?1:0)+offered.length+list.filter(i=>i.unread&&i.id!==open).length+arrived.length+drafted.length+sorted.length+met1.length+(talking?0:answered.length?1:0)+(s.newer&&!s.newer.seen?1:0)
 // Conditions taken in from an overlapping item stand after the item's own.
 const acceptOf=(id:string)=>[...words[id].accept,...(entries.find(e=>e.id===id)?.took??[]).flatMap(t=>(t.accept??[]).map(n=>words[t.id]?.accept[n]).filter(Boolean))]
 // A condition without a screen is checked the same way; the place it is taken to is its result, shown on the item itself.
 const stops=(id:string):Stop[]=>{const all=acceptOf(id).map((c,i)=>({...c,i,own:!c.on})), res=(c:{i:number;how?:string})=>!!runOf(id,c.i)||!!c.how
  return item(id)?.stage==='check'&&all.some(c=>c.on||res(c))?all.map(c=>c.own?{...c,on:'.result.framed',go:id}:c):all.filter(c=>c.on)}
 /** The items made from the same wishes as this one, this one first. */
 const besideOf=(i?:Item)=>i?.e?.from?.length?entries.filter(e=>e.from?.some(f=>i.e!.from!.some(x=>x.wish===f.wish))).map(e=>({id:e.id,title:words[e.id]?.ask??e.title,art:words[e.id]?.art??e.art??1})).sort((a,b)=>Number(b.id===i.id)-Number(a.id===i.id)):[]
 /** What was adopted before and contradicts this plan, and what is waiting that the item takes in or makes needless. */
 const clashOf=(id:string,plan:string)=>(rules.clash[id]?.[plan]??[]).map(x=>list.find(i=>i.id===x)).filter(x=>!!x)
 const foldsOf=(id:string)=>(rules.folds[id]??[]).map(x=>entries.find(e=>e.id===x)!)
 const endOf=(i:Item):{note:string;short:string;to:string}=>i.stage==='void'?{note:`「${titleOf(i.st?.by)}」に置き換え`,short:`無効：「${titleOf(i.st?.by)}」に置き換え`,to:i.st?.by??''}:{short:i.e?.merged?.kind==='in'?`「${titleOf(i.e.merged.into)}」に取り込み済み`:`取り下げ：${i.e?.merged?.why??''}`,note:`${i.e?.merged?.kind==='in'?`「${titleOf(i.e.merged.into)}」に取り込み：`:''}${i.e?.merged?.why??''}`,to:i.e?.merged?.into??''}
 // What Claude inside the page is told comes from the same list, statuses and conditions as the screens, so that the two never differ.
 // The work Claude is doing now, told to the Claude inside the page the way it stands on the screen.
 const stopped=(i:Item)=>{const x=stopOf(i,s.doing??{},Date.now());return x&&`${x.stage||'開始前'}で停止${x.asked?'（再開を依頼済み）':''}`}
 const told=(d?:Doing)=>d&&lineOf(d,Date.now())
 const known=():Known[]=>list.map(i=>({title:i.title,kind:i.kind==='product'?'プロダクト':'作り方',status:stateOf(i),作業中:told(itemWork(i,s.doing??{})),操作待ち:waits(i)?.text,停止中:stopped(i),範囲:i.e?.scope&&{変更する:i.e.scope.change,変更しない:i.e.scope.keep},改善案の根拠:i.e?.improve&&{データ:i.e.improve.data,数値:i.e.improve.proof.rows.map(r=>`${r.name} ${r.n}${i.e!.improve!.proof.unit}`)},trouble:words[i.id]?.trouble??i.e?.trouble??'',rank:i.rank,answers:(words[i.id]?.answers??[]).map(a=>({name:a.name,out:a.out})),pick:words[i.id]?.pick,shows:words[i.id]?.shows,変更の中身:describeInside(runs[i.id]?.inside,kept),accept:(words[i.id]?acceptOf(i.id):[]).map(({go,on,to,tap,how,...a},n)=>{const r=runOf(i.id,n);return r?{...a,how:`${r.act}。実際の結果：${r.got}（${matches(r)?'一致':'不一致'}）${(r.points??[]).map(p=>`。絵で確認できること：${p.text}`).join('')}`}:['check','done'].includes(i.stage)?{...a,how}:a}),decided:i.stage==='void'?`${i.a?.said}（無効。「${titleOf(i.st?.by)}」に置き換え）`:i.stage==='out'?`採用していない（${endOf(i).note}）`:i.a?.said,reason:i.reason||undefined}))
 // Every condition with what a survey found and what is left, those of the next goal's draft too, since the screen shows them.
 const condFacts=(c:Cond)=>({条件:c.name,アイテム:forCond(c).map(i=>`${i.title}（${i.state}）`),...(c.now&&{達成状況:{good:'良好',part:'途中',none:'未着手'}[c.now.level],できていること:c.now.have,残り:c.now.left.map(l=>`${l.text}（${l.item?stateOf(list.find(i=>i.id===l.item)!):'未着手'}）`),...(c.now.map&&{図の内容:describe(c.now.map)}),...(c.now.structure&&{図の内容:'このゴールの構成と同じ'}),...(c.now.made&&{内訳:c.now.made.map(thing)})})})
 const goalFacts=({kind:k,goal,met,ripe,news:goalNews}:typeof both[number])=>goal&&{ゴール:goal.text||'未採用',背景:goal.why,[k==='product'?'プロダクトの構成':'ハーネスの構成']:describeAll(structures[k]),...(k==='product'&&{...(scenes.length&&{今のプロダクト:scenes.map(x=>({場面:x.name,できること:x.list.map(a=>a.says)}))}),脆弱性の検査:describeSecurity(s.security)}),達成条件:goal.conds.map((c,i)=>({...condFacts(c),達成:met[i]})),達成の判断:goal.done?'達成した':ripe?'判断待ち':goal.lack?`まだ足りない（${goal.lack.said}）`:'まだ',作業中:goal.next||!draftWork(k,goal,s.doing??{})?undefined:`${goalWorkName(!!goal.done)}（${told(draftWork(k,goal,s.doing??{}))}）`,提案:goal.next?{種類:goalNews,ゴール:goal.next.text,達成条件:(goal.next.conds??[]).map(condFacts),元の会話:goal.next.said?.map(s=>s.text)??[]}:'なし',達成したゴール:(goal.log??[]).filter(l=>l.done).map(l=>l.text),変更前のゴール:(goal.log??[]).filter(l=>!l.done).map(l=>l.text)}
 // Which conversation a message belongs to. Older messages have only the name of what they were about, or the item that was made from them.
 const targetOf=(s:Said)=>s.of??(s.about===goalName('harness')?'harness':s.about?list.find(i=>i.title===s.about||i.e?.title===s.about)?.id??'product':s.items?.length===1?s.items[0]:'product')
 const talks:Talking[]=[...list.filter(i=>i.id===open),...wholes,...list.filter(i=>i.id!==open&&said.some(s=>targetOf(s)===i.id))].map(({id,title,art})=>({id,title,art,news:answered.filter(s=>targetOf(s)===id).length}))
 // Home speaks for the backlog it shows; a reply in the other one is in the notices.
 const ours=(s:Said)=>{const t=targetOf(s);return(t==='harness'||list.find(i=>i.id===t)?.kind==='harness'?'harness':'product')===kind}, heardHere=answered.filter(ours), waiting=said.some(s=>!s.reply&&!s.fail&&ours(s))
 const spent=spentOf(list.filter(i=>i.stage==='done').sort((a,b)=>(b.st?.doneAt??0)-(a.st?.doneAt??0)).map(i=>({id:i.id,title:i.title,usage:i.e?.usage})),rules.estimates)
 const counted=measure(history,shaped,s.remarks,here.week,own.active)
 /** `about` is the conversation and the screen in use. An item that is finished and not spoken of there is told in short, so that the backlog can grow. */
 const facts=(about='')=>({使用量:toldSpent(spent),items:known().map((k,n)=>{const i=list[n];return i.id===open||!['done','out','void'].includes(i.stage)||about.includes(k.title)?k:{title:k.title,kind:k.kind,status:k.status,trouble:k.trouble,accept:k.accept.map(a=>a.name),decided:k.decided}}),mixes:mixes.filter(m=>m.state!=='apart').map(m=>({名前:m.name,アイテム:m.items.map(i=>i.title),関係:m.kind==='same'?'重複':'関連',共通点:m.shared,理由:m.why,状況:m.on?(m.kind==='same'?'1件に統合済み':'まとめて検討中'):'Claudeが提案中'})),wishes:shaped.map(w=>({要望:w.said,日付:new Date(w.at).toLocaleString('ja-JP'),対象:w.target||undefined,対応状況:w.state,作業中:told(wishWork(w,s.doing??{})),対応:w.became})),own:{使用中:own.active.map(p=>{const e=effects[p.id];return{原則:p.name,...toldOf(p),同じ指摘:p.from?{追加前:e.before,追加後:e.after,追加後の指摘:e.again}:undefined}}),追加前の案:set.length?set.map(p=>({原則:p.name,...toldOf(p)})):undefined,[change?'変更案':'追加案']:own.proposed&&{原則:own.proposed.name,...toldOf(own.proposed),[change?'今の原則':'統合する原則']:kept.find(p=>p.id===own.proposed!.with)?.name}},history:history.map(h=>({日時:new Date(h.at).toLocaleString('ja-JP'),アイテム:h.title,採用した案:h.plan.name,採用しなかった案:h.others.map(o=>o.name),結果:h.end,差し戻し:h.back.length?h.back.map(b=>b.reason??''):undefined})),measured:{...Object.fromEntries([...counted.rows,counted.again,counted.back].map(r=>[r.name,{今週:r.week,先週:counted.had?r.last:'データなし',合計:r.all}])),やり直しの原因:counted.causes.map(c=>({アイテム:c.title,種類:c.what,フィードバック:c.said||undefined})),同じ指摘:counted.same.map(r=>({名前:r.name,対策前:r.before,対策後:r.after??'対策なし',経過:r.steps.map(s=>s.fix?`対策：${s.fix}`:s.said)}))},画面のバージョン:{使用中:used,新しいバージョン:s.newer&&{バージョン:s.newer.version,変更内容:s.newer.list.flatMap(v=>v.list.map(c=>`${v.version} ${c.kind}：${c.text}`)),更新の依頼:s.newer.asked?'送信済み':'未送信'}},goal:Object.fromEntries(both.filter(b=>b.goal).map(b=>[goalName(b.kind),goalFacts(b)]))})
 return{scenes,waits,estimateOf,spent,own,effects,change,list,history,counted,item,mine,queue,yours,making,done,over,lead,groups,sorts,path,turns,next,testing,shaped,formed,forCond,met,ripe,sort,goalNews,pending,answered,back,arrived,sorted,itemOf,met1,drafted,both,count,answerOf,titleOf,logOf,runOf,leftOf,acceptOf,stops,besideOf,heldBy,clashOf,foldsOf,endOf,facts,targetOf,talks,heardHere,waiting,mixes,offers,joined,offered}
}
export type View=ReturnType<typeof view>
