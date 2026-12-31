import {renew as askRenew,guard as askGuard,mend as askMend,principle as askPrinciple,adoptPlan,adoptMix,mix,keepOld,restore as putBack,step as move1,finishWork,reorder,correct,hurry,goOn as askGoOn,resume as askResume,pressGoal as judgeGoal,refused,type Command,type Refused,type Stored as Known1} from './rules'
import {after,onScreen,alike} from './stored'
import {tick} from 'svelte'
import {type Press} from './goal'
import {describeDevice} from './device'
import {answer} from './reply'
import {hold,keep as store,canSend,carry,stored,keepSaid,keepSurely,type Status,type Wish,type Entry,type Order,type Said,type Mix} from './send'
import {saving,type Saving} from './saving'
import {calm,app} from './state.svelte'
import {go,inView} from './go.svelte'

// One press: the command says what Claude is told and what is written. Once it has been sent, the screen follows it without waiting for the database.
export const base=():Known1=>({words:app.words,runs:app.runs,goals:app.goals,sent:$state.snapshot(app.sent) as {[id:string]:Status},entries:$state.snapshot(app.entries) as Entry[],order:$state.snapshot(app.order) as Order,mixes:$state.snapshot(app.mixes) as Mix[],wishes:$state.snapshot(app.wishes) as Wish[],doing:app.doing,update:app.update,security:app.security,principles:app.principles})
export async function perform(what:string,c:Command|Refused,el:Element):Promise<string[]|false>{
  if(refused(c)){app.sending='';app.problem=c.refused;return false}
  app.sending=what
  // Another device, a thread or the app on a PC may have changed a document since it was shown. What it wrote must not be lost: the screen takes it in, and the person presses again.
  // How far the work is changes all the time and is only ended here, so it is no news.
  const seen=c.writes.filter(w=>!w.path.startsWith('doing/')),now=await Promise.all(seen.map(w=>stored(w.path))),news=seen.flatMap((w,i)=>now[i]===undefined||alike(now[i],onScreen(base(),w.path))?[]:[{op:'set' as const,path:w.path,data:now[i]}])
  if(news.length){const id=news[0].path.split('/')[1];take(after(base(),news.filter(w=>w.data)));app.sending='';app.lacking=false;app.problem=(news[0].path.startsWith('goals/')?'ゴール':news[0].path==='order/now'?'優先順位':news[0].path==='product/principles'?'原則':`「${app.v.titleOf(id)}」`)+'は、ほかの画面かスレッドで更新されています。最新の内容を表示したので、確認してください。';return false}
  hold(true)
  const {bad,lost}=await carry(c.text,el,c.writes);if(!bad&&!lost.length)await shows?.done()
  // What was pressed first, then what has come meanwhile: Claude may already have gone on.
  if(!bad)take(after(base(),c.writes))
  hold(false);app.problem=bad;app.sending=''
  if(bad){app.ready=await canSend();return false}
  return lost
 }
export const take=(n:Known1)=>{app.sent=n.sent;app.entries=n.entries;app.order=n.order;app.goals=n.goals;app.mixes=n.mixes??[];app.wishes=n.wishes??[];app.doing=n.doing??{};app.update=n.update;app.security=n.security;app.principles=n.principles}
// The part that was pressed is the only one that says 保存中; the others keep their look and wait (`data-hold`).
let pressed:Element|null=null
export const press=(e:MouseEvent)=>{const b=(e.target as Element).closest?.('button');if(!b)return;if(app.sending&&b.matches('[data-hold],[data-saving]')){e.preventDefault();e.stopPropagation();return}if(!app.sending)pressed=b}
let shows:Saving|undefined
export async function pressGoal(what:Press,ev:Event){
  if(app.sending||!app.goal)return
  if(what==='lack'&&!app.lacking){app.lacking=true;app.why='';app.problem='';await tick();app.sheet?.focus({preventScroll:true});return}
  const el=ev.currentTarget as Element,said=app.why.trim(),k=app.kind;app.sending='goal'
  if(await perform('goal',judgeGoal(base(),k,what,said,Date.now()),el)){app.lacking=false;app.why='';scrollTo({top:0,behavior:calm()?'auto':'smooth'})}
 }
export async function pressMix(what:'mix'|'apart'|'undo',ev:Event){if(app.sending)return;const id=app.open;if(await perform('mix',mix(base(),id,what,Date.now()),ev.currentTarget as Element)){if(what==='apart')go('');else scrollTo({top:0,behavior:calm()?'auto':'smooth'})}}
export async function adoptAll(picks:{[id:string]:string},ev:Event){
  if(app.sending||!app.mixed)return;const el=ev.currentTarget as Element,m=app.mixed;app.sending='mix'
  if(await perform('mix',adoptMix(base(),m.id,picks,Object.fromEntries(m.ids.map(i=>[i,app.v.foldsOf(i).map(e=>e.id)])),Date.now()),el))go('')
 }
export async function decide(name:string,ev:Event){
  if(app.sending)return
  // The button is read before anything is awaited: the event forgets it as soon as the press has been handled.
  const el=ev.currentTarget as Element,id=app.open,reason=app.why.trim(),olds=app.clash.map(o=>o!.id),taken=app.folds.map(e=>e.id)
  if(await perform('decide',adoptPlan(base(),id,name,{reason,olds,folds:taken,t:Date.now()}),el)){app.asking='';app.why='';scrollTo({top:0,behavior:calm()?'auto':'smooth'})}
 }
// The person keeps what was adopted before, so the new item is withdrawn instead.
export async function stay(ev:Event){if(!app.sending&&await perform('change',keepOld(base(),app.open,app.clash[0]!.id,Date.now()),ev.currentTarget as Element)){app.asking='';scrollTo(0,0)}}
export async function restore(id:string,ev:Event){if(!app.sending)await perform('restore',putBack(base(),id,Date.now()),ev.currentTarget as Element)}
// Everything else that happens to a decision is added to its log; nothing earlier is taken away.
export async function change(what:Parameters<typeof move1>[2],ev:Event){
  if(app.sending)return
  if(await perform('change',move1(base(),app.open,what,{text:app.why,t:Date.now()}),ev.currentTarget as Element)){app.asking='';app.writing=false;app.why='';scrollTo(0,0)}
 }
export const redo=(e:Event)=>change('redo',e)
export const undone=(e:Event)=>change('undone',e)
export const reopen=(e:Event)=>change('reopen',e)
export const keep=(e:Event)=>change('why',e)
// The person accepts what was built against its conditions, or sends it back with what is missing.
export const accept=(e:Event)=>change('accept',e)
export const refuse=(e:Event)=>change('refuse',e)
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
  if(!('fail' in r))for(const x of app.v.testing){const c=finishWork(base(),x,Date.now());if(!refused(c)){take(after(base(),c.writes));await store(c.writes)}}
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
  if(await perform('order',reorder(base(),[...app.draft!],$state.snapshot(app.touched),Date.now()),ev.currentTarget as Element))app.draft=null
 }
export const fix=async(text:string,ev:Event)=>{await perform('fix',correct(base(),app.it!.id,text),ev.currentTarget as Element)}
export const renew=async(ev:Event)=>{if(!app.sending)await perform('renew',askRenew(base(),Date.now()),ev.currentTarget as Element)}
export const guard=async(ev:Event)=>{if(!app.sending)await perform('guard',askGuard(base(),Date.now()),ev.currentTarget as Element)}
export const mend=async(name:string,ev:Event)=>{if(!app.sending)await perform('mend',askMend(base(),name,Date.now()),ev.currentTarget as Element)}
export const principle=async(id:string,what:'add'|'decline'|'all',ev:Event)=>{if(!app.sending)await perform('principle',askPrinciple(base(),id,what,Date.now()),ev.currentTarget as Element)}
const own=async(what:string,c:()=>Command|Refused,ev:Event)=>{if(!app.sending)await perform(what,c(),ev.currentTarget as Element)}
export const goOn=(ev:Event)=>own('goOn',()=>askGoOn(base(),app.open,Date.now()),ev)
export const resume=(stage:string,ev:Event,id=app.open)=>own('resume',()=>askResume(base(),id,stage,Date.now()),ev)
export const first=async(ev:Event)=>{await perform('want',hurry(base(),app.it!.id,Date.now()),ev.currentTarget as Element)}
export async function copy(t:string){try{await navigator.clipboard.writeText(t);app.copied=t}catch{app.problem=`コピーできませんでした。プロジェクトのチャットで「${t}」と送信してください。`}}
export function showSaving(){
 $effect(()=>{if(app.sending){const s=shows=saving(pressed);return()=>{s.end();shows=undefined}}})
}
