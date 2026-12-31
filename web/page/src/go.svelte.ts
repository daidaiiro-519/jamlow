import {stateOf} from './query'
import {tick} from 'svelte'
import {canSend,put,saw} from './send'
import {tabOf,calm,REVIEW,app} from './state.svelte'

export function look(id:string){if(app.sent[id]&&(app.sent[id].doneAt??0)>(app.sent[id].seen??0)){app.sent={...app.sent,[id]:{...app.sent[id],seen:Date.now()}};saw(id)}}
let listTop=0
export function openFrom(id:string){const l=app.open;listTop=scrollY;go(id);app.fromList=l||'home'}
export function openSide(id:string){const here={open:app.open,y:scrollY,list:app.fromList};app.sides=app.open?[...app.sides,here]:[here];go(id)}
export function openChanges(){app.reading=false;if(app.newer&&!app.newer.seen)saw('update','product');openSide('changes')}
export async function closeSide(){const s=app.sides.at(-1);app.sides=app.sides.slice(0,-1);go(s?.open??'');if(s){app.fromList=s.list;if(s.kind)app.kind=s.kind;await tick();scrollTo(0,s.y)}}
/** The points of 振り返り lead home, a table behind them to the points, also after the page was loaded again there. */
export const closeReview=()=>{const to=app.open==='review'?'':app.open==='review-cause'?'review-usage':'review';return app.sides.at(-1)?.open===to?closeSide():go(to)}
export function openMember(id:string){const m=app.open;go(id);app.fromMix=m}
export async function goBack(){if(app.fromMix)return go(app.fromMix);if(!app.fromList)return go('');go(app.fromList==='home'?'':app.fromList);await tick();scrollTo(0,listTop)}
export function go(id:string){if(app.open)look(app.open);app.moved=[];app.fromList='';app.fromMix='';if(!id){app.allWishes=false;app.pastOpen=''}app.news=false;app.open=id;if(id==='review'||id in REVIEW)app.kind='harness';app.talking=false;app.draft=null;app.asking='';app.altering=false;app.lacking=false;app.writing=false;const k=app.v.list.find(i=>i.id===id)?.kind;if(k){app.kind=k;app.wishes.filter(w=>(w.doneAt?w.doneAt>(w.seen??0):!w.seen&&app.entries.some(e=>e.from?.some(f=>f.wish===w.id)))&&app.v.itemOf(w)===id).forEach(w=>saw(w.id,'wishes'))}const e=app.entries.find(x=>x.id===id);if(e?.madeAt&&app.words[id]&&e.madeAt>(e.seen??0)){app.entries=app.entries.map(x=>x.id===id?{...x,seen:Date.now()}:x);saw(id,'items')}if(id==='goal'&&app.goal?.next&&!app.goal.next.seen)put('goals/'+app.kind,{next:{...app.goal.next,seen:Date.now()}});else if(id==='goal'&&app.v.ripe&&!app.goal!.seen)put('goals/'+app.kind,{seen:Date.now()});app.copied='';app.problem='';if(!app.halfway)app.stuck=undefined;app.why='';app.writing=false;canSend().then(v=>app.ready=v);scrollTo(0,0);const m=app.mixes.find(m=>m.id===id);if(m&&m.at>(m.seen??0)){app.mixes=app.mixes.map(x=>x.id===id?{...x,seen:Date.now()}:x);saw(id,'mixes')}}
export const seeing=(name:string)=>{app.seen=name}
export async function ring(){app.fresh=app.v.list.filter(i=>i.unread).map(i=>i.id);app.news=true;await tick();app.shut?.focus({preventScroll:true});app.fresh.forEach(look)}
export async function quiet(){app.news=false;await tick();app.bell?.focus({preventScroll:true})}
export async function ask(name:string){app.asking=name;app.why='';app.told=false;app.problem='';if(!app.halfway)app.stuck=undefined;await tick();app.sheet?.focus({preventScroll:true})}
// The words on the screen under the conversation, so that 「これ」 can be understood.
export const inView=()=>[...document.querySelector('#app')?.children??[]].filter(e=>!e.matches('.veil,.talk')).map(e=>(e as HTMLElement).innerText??'').join('\n').replace(/\s*\n\s*/g,'\n').slice(0,6000)
export function talkTo(id=!app.about&&app.v.heardHere.length?app.v.targetOf(app.v.heardHere.at(-1)!):app.place){app.talkAt=id;app.talking=true}
// What changed may stand under another status than the one shown now.
export async function toMoved(){const ids=app.moved;app.moved=[];const i=app.v.list.find(i=>ids.includes(i.id)&&i.kind===app.kind)??app.v.list.find(i=>ids.includes(i.id));if(i&&!['void','out'].includes(i.stage)){app.kind=i.kind;app.tabs1={...app.tabs1,[app.kind]:tabOf(stateOf(i))};if(i.stage==='done')app.all=true;await tick()}const e=[...document.querySelectorAll<HTMLElement>('[data-id]')].find(e=>ids.includes(e.dataset.id!));if(!e)return scrollTo({top:0,behavior:calm()?'auto':'smooth'});e.scrollIntoView({block:'center',behavior:calm()?'auto':'smooth'});e.classList.add('newly');setTimeout(()=>e.classList.remove('newly'),2600)}
