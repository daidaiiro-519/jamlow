import {renew as askRenew,guard as askGuard,mend as askMend,principle as askPrinciple,adoptPlan,adoptMix,mix,keepOld,restore as putBack,step as move1,finishWork,reorder,correct,hurry,goOn as askGoOn,resume as askResume,cancelNext as askCancel,triage as askTriage,pressGoal as judgeGoal,refused,type Command,type Refused,type Stored as Known1} from './rules'
import {after,onScreen,alike} from './stored'
import {tick} from 'svelte'
import {type Press} from './goal'
import {describeDevice} from './device'
import {answer} from './reply'
import {begin,finish,moved,back,halves,keepWhole,ofEvents,type Operation} from './operate'
import {readable} from './readable'
import {hold,canSend,stores,raw,say,keepSaid,keepSurely,type Status,type Wish,type Entry,type Order,type Said,type Mix} from './send'
import {saving,type Saving} from './saving'
import {calm,app} from './state.svelte'
import {go,inView} from './go.svelte'

// One press: the command says what is written and what Claude is told. The use case (operate.ts) keeps it first and tells Claude after; this file follows it on the screen.
export const base=():Known1=>({words:app.words,runs:app.runs,goals:app.goals,sent:$state.snapshot(app.sent) as {[id:string]:Status},entries:$state.snapshot(app.entries) as Entry[],order:$state.snapshot(app.order) as Order,mixes:$state.snapshot(app.mixes) as Mix[],wishes:$state.snapshot(app.wishes) as Wish[],doing:app.doing,update:app.update,security:app.security,principles:app.principles,playback:app.playback,events:app.events})
const nameOf=(path:string)=>ofEvents(path)?'これまでの流れ':path.startsWith('goals/')?'ゴール':path==='order/now'?'優先順位':path==='product/principles'?'原則':path==='product/playback'?'プレイバック':path.startsWith('product/')?'プロダクトの設定':`「${app.v.titleOf(path.split('/')[1])}」`
const ELSEWHERE='は、ほかの画面かスレッドで更新されています。'
/** What a press writes, by what the person knows it as, and whether all of it is kept. */
/** Its event goes with them, and is told only where nothing else is left. */
export const partsOf=(o:Operation)=>{const own=o.left.every(w=>ofEvents(w.path)),l=o.writes.filter(w=>own||!ofEvents(w.path));return[...new Set(l.map(w=>nameOf(w.path)))].map(name=>({name:name.replace(/^「(.*)」$/,'$1'),kept:!o.left.some(w=>nameOf(w.path)===name)}))}
/** Runs a press. `then` is what the screen does once it is kept, also where that takes a second try. True once it is kept. */
export async function perform(what:string,c:Command|Refused,el:Element,then=()=>{}):Promise<boolean>{
  if(app.halfway){app.sending='';return false}
  app.stuck=undefined
  if(refused(c)){app.sending='';app.problem=c.refused;return false}
  app.sending=what;app.problem=''
  // What the press was decided on. The screen may take in newer things while the documents are read.
  const s=base(),seen=Object.fromEntries(c.writes.map(w=>[w.path,onScreen(s,w.path)])),o=await begin(c)
  if(!o){app.stuck={stage:'unsaved',what,o:{c,text:c.text,writes:c.writes,left:c.writes,was:{}},then,seen};app.sending='';return false}
  // Another device, a thread or the app on a PC may have changed a document since it was shown. What it wrote must not be lost: the screen takes it in, and the person presses again.
  // How far the work is changes all the time and is only ended here, so it is no news.
  if(await outdated(o,seen))return false
  return follow(what,o,el,then)
 }
const shown=(path:string,d:any)=>d&&readable(...path.split('/') as [string,string],d)
/** Whether somebody has changed what the press was decided on. Then the screen takes it in instead. */
async function outdated(o:Operation,seen:{[path:string]:any}):Promise<boolean>{
  const news=await stores()?Object.keys(seen).filter(p=>!p.startsWith('doing/')&&!alike(shown(p,o.was[p]),seen[p])):[]
  if(news.length){adopt(news.map(p=>({path:p,data:shown(p,o.was[p])})));app.sending=''}
  return news.length>0
 }
/** Takes in what somebody else has written meanwhile. */
function adopt(news:{path:string;data:any}[]){take(after(base(),news.filter(w=>w.data).map(w=>({op:'set' as const,...w}))));app.lacking=false;app.stuck=undefined;app.problem=nameOf(news[0].path)+ELSEWHERE+'最新の内容を表示したので、確認してください。'}
async function follow(what:string,all:Operation,el:Element,then:()=>void):Promise<boolean>{
  hold(true)
  const o=await finish(all)
  if(o.left.length){
   // What was kept so far is not shown as done: the screen stays as it was until the rest is kept or taken back.
   const part=o.writes.slice(0,o.writes.length-o.left.length).some(w=>!ofEvents(w.path));if(!part)hold(false)
   app.stuck={stage:part?'part':'unsaved',what,o,then};app.sending='';return false}
  const why=await say(o.text,el)
  if(!why)await shows?.done()
  // What was pressed first, then what has come meanwhile: Claude may already have gone on.
  take(after(base(),o.writes));hold(false);app.stuck=undefined;app.sending=''
  if(why){app.unsent={why,texts:[...app.unsent?.texts??[],o.text]};app.ready=await canSend()}
  then();return true
 }
/** もう一度保存, 残りを保存. */
export async function again(ev:Event){
  const s=app.stuck,el=ev.currentTarget as Element;if(app.sending||!s||s.stage==='back')return
  app.sending=s.what
  // Nothing could be read the last time.
  const o=s.seen?await begin(s.o.c):s.o
  if(!o){app.stuck={...s};app.sending='';return}
  if(s.seen&&await outdated(o,s.seen))return
  const news=await stores()?await moved(o):[]
  if(news.length&&s.stage==='unsaved'){const l=await Promise.all(news.map(async path=>({path,data:shown(path,await raw(path))})));adopt(l);app.sending='';return}
  if(news.length){app.stuck={...s,why:nameOf(news[0])+ELSEWHERE+'「元に戻す」を押してください。'};app.sending='';return}
  await follow(s.what,o,el,s.then)
 }
/** 元に戻す. */
export async function takeBack(ev:Event){
  const s=app.stuck,el=ev.currentTarget as Element;if(app.sending||s?.stage!=='part')return
  app.sending=s.what;const r=await back(s.o)
  // All of it has arrived meanwhile, and what happened stays: it goes on as if it had been kept at once.
  if(r.done){await follow(s.what,{...s.o,left:[]},el,s.then);return}
  if(r.ok){hold(false);app.stuck={...s,stage:'back',why:r.kept.length?r.kept.map(nameOf).join('、')+ELSEWHERE+'その内容は変更していません。':undefined}}
  else app.stuck={...s,why:'元に戻せませんでした。通信を確認して、もう一度押してください。'}
  app.sending=''
 }
/** キャンセル, where nothing was kept. The note of it may still have arrived: then it is taken away, so that nobody finishes what the person gave up. */
export async function giveUp(ev:Event):Promise<boolean>{
  const s=app.stuck,el=ev.currentTarget as Element;if(app.sending||s?.stage!=='unsaved')return false
  if(s.seen||s.o.left.length===s.o.writes.length&&!ofEvents(s.o.writes[0].path)){app.stuck=undefined;return true}
  app.sending=s.what;const r=await back(s.o)
  if(r.done){await follow(s.what,{...s.o,left:[]},el,s.then);return true}
  app.sending='';app.stuck=r.ok?undefined:{...s,why:'キャンセルできませんでした。通信を確認して、もう一度押してください。'}
  return r.ok
 }
/** What a press left halfway, on a page that is gone or on another device, is finished by whoever has the page open. Claude is told only once the person says so. */
const HALF=30000,trying=new Set<string>()
export function resumeHalf(){
  for(const [of,d] of Object.entries(app.events)){const p=d.pending;if(!p||trying.has(of))continue
   trying.add(of);setTimeout(async()=>{
    // The press on this screen has its own buttons for it.
    const own=app.sending||app.stuck,text=own?undefined:await halves(of)
    trying.delete(of)
    if(text){app.unsent={why:'前の操作の残りを、保存しました。',texts:[...app.unsent?.texts??[],text]};app.ready=await canSend()}
    else if(app.events[of]?.pending)setTimeout(resumeHalf,HALF)
   },Math.max(0,p.event.at+HALF-Date.now()))}
 }
/** もう一度送信. */
export async function sendAgain(ev:Event){
  const u=app.unsent;if(app.sending||!u)return
  app.sending='send';const why=await say(u.texts.join('\n\n'),ev.currentTarget as Element)
  if(!why)await shows?.done()
  app.unsent=why?{...u,why}:undefined;app.sending='';app.ready=await canSend()
 }
export const take=(n:Known1)=>{app.sent=n.sent;app.entries=n.entries;app.order=n.order;app.goals=n.goals;app.mixes=n.mixes??[];app.wishes=n.wishes??[];app.doing=n.doing??{};app.update=n.update;app.security=n.security;app.principles=n.principles;app.playback=n.playback;app.events=n.events??{}}
const toTop=()=>scrollTo({top:0,behavior:calm()?'auto':'smooth'})
// The part that was pressed is the only one that says 保存中; the others keep their look and wait (`data-hold`).
let pressed:Element|null=null
export const press=(e:MouseEvent)=>{const b=(e.target as Element).closest?.('button');if(!b)return;if((app.sending||app.halfway&&!b.closest('.unkept'))&&b.matches('[data-hold],[data-saving]')){e.preventDefault();e.stopPropagation();return}if(!app.sending)pressed=b}
let shows:Saving|undefined
export async function pressGoal(what:Press,ev:Event){
  if(app.sending||!app.goal)return
  if(what==='lack'&&!app.lacking){app.lacking=true;app.why='';app.problem='';await tick();app.sheet?.focus({preventScroll:true});return}
  const el=ev.currentTarget as Element,said=app.why.trim(),k=app.kind;app.sending='goal'
  await perform('goal',judgeGoal(base(),k,what,said,Date.now()),el,()=>{app.lacking=false;app.asking='';app.why='';toTop()})
 }
export async function pressMix(what:'mix'|'apart'|'undo',ev:Event){if(app.sending)return;const id=app.open;await perform('mix',mix(base(),id,what,Date.now()),ev.currentTarget as Element,()=>{if(what==='apart')go('');else toTop()})}
export async function adoptAll(picks:{[id:string]:string},ev:Event){
  if(app.sending||!app.mixed)return;const el=ev.currentTarget as Element,m=app.mixed;app.sending='mix'
  await perform('mix',adoptMix(base(),m.id,picks,Object.fromEntries(m.ids.map(i=>[i,app.v.foldsOf(i).map(e=>e.id)])),Date.now()),el,()=>go(''))
 }
export async function decide(name:string,ev:Event){
  if(app.sending)return
  // The button is read before anything is awaited: the event forgets it as soon as the press has been handled.
  const el=ev.currentTarget as Element,id=app.open,reason=app.why.trim(),olds=app.clash.map(o=>o!.id),taken=app.folds.map(e=>e.id)
  await perform('decide',adoptPlan(base(),id,name,{reason,olds,folds:taken,t:Date.now()}),el,()=>{app.asking='';app.why='';toTop()})
 }
// The person keeps what was adopted before, so the new item is withdrawn instead.
export async function stay(ev:Event){if(!app.sending)await perform('change',keepOld(base(),app.open,app.clash[0]!.id,Date.now()),ev.currentTarget as Element,()=>{app.asking='';scrollTo(0,0)})}
export async function restore(id:string,ev:Event){if(!app.sending)await perform('restore',putBack(base(),id,Date.now()),ev.currentTarget as Element)}
// Everything else that happens to a decision is added to its log; nothing earlier is taken away.
export async function change(what:Parameters<typeof move1>[2],ev:Event,then=()=>{}){
  if(app.sending)return
  await perform('change',move1(base(),app.open,what,{text:app.why,t:Date.now()}),ev.currentTarget as Element,()=>{app.asking='';app.writing=false;app.why='';scrollTo(0,0);then()})
 }
export const redo=(e:Event)=>change('redo',e)
export const undone=(e:Event)=>change('undone',e)
export const reopen=(e:Event)=>change('reopen',e)
export const keep=(e:Event)=>change('why',e)
// The person accepts what was built against its conditions, or sends it back with what is missing.
export const accept=(e:Event,then?:()=>void)=>change('accept',e,then)
export const refuse=(e:Event,then?:()=>void)=>change('refuse',e,then)
export async function respond(s:Said):Promise<boolean>{
  if(s.id in app.live)return true
  const screen=inView()
  app.live={...app.live,[s.id]:''};const {id,fail,...rest}=s,t=Date.now()
  if(!await keepSaid(id,{...rest,sent:s.sent??t,page:t},true)){const {[id]:_,...o}=app.live;app.live=o;return false}
  let tries=s.tries??[]
  const r=await answer(s,app.said.filter(b=>app.v.targetOf(b)===app.v.targetOf(s)),{...app.v.facts([screen,s.about,s.said,...app.said.filter(b=>app.v.targetOf(b)===app.v.targetOf(s)).slice(-20).flatMap(b=>[b.said,b.reply])].join('\n')),device:app.device&&describeDevice(app.device),screen,target:app.v.talks.find(t=>t.id===app.v.targetOf(s))?.title??s.about??''},x=>app.live={...app.live,[id]:x},a=>{tries=[...tries,a].slice(-6);keepSaid(id,{tries})})
  // Where it cannot be kept, it still stands on this screen.
  if(!app.said.find(b=>b.id===id)?.reply){const save='fail' in r?r:{...r,replyAt:Date.now()};app.said=app.said.map(b=>b.id===id?{...b,...save}:b);await keepSurely(id,save)}
  const {[id]:_,...o}=app.live;app.live=o
  // The first reply that arrives is the proof that this decision works.
  if(!('fail' in r))for(const x of app.v.testing){const c=finishWork(base(),x,Date.now());const l=refused(c)?undefined:await keepWhole(c);if(l)take(after(base(),l))}
  return true
 }
export function edit(){app.draft=app.v.queue.map(i=>i.id);app.touched=[...(app.order.moved??[])];app.problem=''}
export async function move(id:string,by:number,ev:Event){
  const b=ev.currentTarget as HTMLButtonElement, d=[...app.draft!], i=d.indexOf(id);[d[i],d[i+by]]=[d[i+by],d[i]];app.draft=d
  if(!app.touched.includes(id))app.touched=[...app.touched,id]
  await tick();if(!b.disabled)b.focus({preventScroll:true});else(b.parentElement!.querySelector('button:not(:disabled)') as HTMLElement)?.focus({preventScroll:true})
 }
export async function saveOrder(ev:Event){
  if(app.sending)return
  if(app.v.queue.every((q,n)=>q.id===app.draft![n])){app.draft=null;return}
  await perform('order',reorder(base(),[...app.draft!],$state.snapshot(app.touched),Date.now()),ev.currentTarget as Element,()=>{app.draft=null})
 }
export const fix=async(text:string,ev:Event)=>{await perform('fix',correct(base(),app.it!.id,text),ev.currentTarget as Element)}
export const renew=async(ev:Event)=>{if(!app.sending)await perform('renew',askRenew(base(),Date.now()),ev.currentTarget as Element)}
export const guard=async(ev:Event)=>{if(!app.sending)await perform('guard',askGuard(base(),Date.now()),ev.currentTarget as Element)}
export const mend=async(name:string,ev:Event)=>{if(!app.sending)await perform('mend',askMend(base(),name,Date.now()),ev.currentTarget as Element)}
export const principle=async(id:string,what:'add'|'decline'|'all',ev:Event)=>{if(!app.sending)await perform('principle',askPrinciple(base(),id,what,Date.now()),ev.currentTarget as Element)}
const own=async(what:string,c:()=>Command|Refused,ev:Event)=>{if(!app.sending)await perform(what,c(),ev.currentTarget as Element)}
export const goOn=(ev:Event)=>own('goOn',()=>askGoOn(base(),app.open,Date.now()),ev)
export const resume=(stage:string,ev:Event,id=app.open)=>own('resume',()=>askResume(base(),id,stage,Date.now()),ev)
export const triage=(id:string,what:'add'|'decline',ev:Event)=>own('triage',()=>askTriage(base(),id,what,Date.now()),ev)
export const cancelNext=(ev:Event)=>own('playback',()=>askCancel(base(),Date.now()),ev)
export const first=async(ev:Event)=>{await perform('want',hurry(base(),app.it!.id,Date.now()),ev.currentTarget as Element)}
export async function copy(t:string){try{await navigator.clipboard.writeText(t);app.copied=t}catch{app.problem=`コピーできませんでした。プロジェクトのチャットで「${t}」と送信してください。`}}
export function showSaving(){
 $effect(()=>{if(app.sending){const s=shows=saving(pressed);return()=>{s.end();shows=undefined}}})
}
