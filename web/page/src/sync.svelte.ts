import type {Update,Remark,Security,Principles,Scenes,Playback,Events} from './format'
import {tick,untrack} from 'svelte'
import {doingOk,type Doing} from './doing'
import {usable,goalName,type Goal,type Of} from './goal'
import {phone,inspect,tryOut,add as addScreen,PROBE,type Device} from './device'
import type {Asked,Me} from './person'
import {whole as drawn,type Structure,type Inside} from './structure'
import type {Words} from './words'
import {place as formalAt,shown as appeared,lift,anchor,keepSpot,lastSpot} from './start'
import {canSend,stored,watch,keepDevice,type Status,type Wish,type Entry,type Order,type Said,type Mix,type Run as RunOf} from './send'
import {stands,whole,LISTS,TABS,REVIEW,app} from './state.svelte'
import {go} from './go.svelte'
import {linked} from './link'
import {respond,resumeHalf} from './act.svelte'

// What another device or a thread changed is taken in without moving what is being looked at.
let begun=false
export function elsewhere(change:()=>void){
  if(!begun)return change()
  const back=anchor(),was=stands();change()
  if(!app.sending&&!app.open){const n=[...stands()].filter(([id,s])=>was.get(id)!==s).map(([id])=>id);if(n.length)app.moved=[...new Set([...app.moved,...n])]}
  tick().then(back)
 }
const resumed=new Set<string>()
export const stay1=()=>keepSpot(app.open,app.kind)
let later=0
export function listen(){
 watch<Words>('plans',all=>elsewhere(()=>app.words=Object.fromEntries(Object.entries(all).filter(([,w])=>whole(w)).map(([id,w])=>[id,{...w,shows:w.shows??'',art:w.art??1,answers:w.answers.map(a=>({...a,say:a.say??a.said}))}]))))
 canSend().then(v=>app.ready=v);
 watch<Status>('answers',all=>elsewhere(()=>app.sent={...app.sent,...all}))
 watch<Events>('events',all=>elsewhere(()=>{app.events=all;resumeHalf()}))
 watch<Wish>('wishes',all=>elsewhere(()=>app.wishes=Object.entries(all).map(([id,w])=>({...w,id})).sort((a,b)=>b.at-a.at)))
 watch<Entry>('items',all=>elsewhere(()=>app.entries=Object.entries(all).map(([id,e])=>({...e,id}))))
 watch<Structure>('product',all=>{const u=all.update as unknown as Update|undefined;app.update=u?.version&&Array.isArray(u.list)?u:undefined;app.security=(all.security as unknown as Security|undefined)?.asked?all.security as unknown as Security:undefined;app.asked=(all.icon as unknown as Asked|undefined)?.asked?all.icon as unknown as Asked:undefined;app.scenes=all.scenes as unknown as Scenes|undefined;{const p=all.products as unknown as typeof app.products;app.products=p?.name&&p.others?.length?p:undefined};app.principles=all.principles as unknown as Principles|undefined;app.playback=(all.playback as unknown as Playback|undefined)?.say?.length?all.playback as unknown as Playback:undefined;app.structures={product:drawn(all.structure)?all.structure:undefined,harness:drawn(all.harness)?all.harness:undefined}})
 watch<Me>('person',all=>app.me=all.me?.use?all.me:undefined)
 watch<{list:RunOf[];inside?:Inside}>('runs',all=>elsewhere(()=>app.runs=all))
 $effect(()=>{const id=app.open;if(app.runs[id]?.inside&&!untrack(()=>app.shots[id]))stored<{[name:string]:string}>('shots/'+id).then(s=>app.shots={...app.shots,[id]:s??{}})})
 formalAt.then(u=>{app.formal=u;if(u)watch<Device>('device',all=>app.devices=all)})
 $effect(()=>{[app.open,app.kind,app.news,app.talking,app.asking,app.altering,app.reading,app.all,app.formal];if(!app.formal||!phone&&app.open!==PROBE)return;let t=setTimeout(measure,900);return()=>clearTimeout(t);function measure(){
  if(document.getElementById('start')||!appeared.at||document.hidden||app.walk){t=setTimeout(measure,900);return}
  // What is open above the screen is measured on its own.
  const top=[...document.querySelectorAll<HTMLElement>('#app [role=dialog]')].at(-1),from=performance.now(),bad=inspect(top),cost=Math.ceil(performance.now()-from)
  const id=(app.open||'home-'+app.kind)+(top?'-'+(top.getAttribute('aria-label')??'sheet'):''),name=(LISTS[app.open]??({'':TABS[app.kind],goal:goalName(app.kind),device:'端末の検査',[PROBE]:'検査用の画面'} as {[k:string]:string})[app.open]??app.v.titleOf(app.open))+(top?`：${top.getAttribute('aria-label')??''}`:'')
  if(app.open===PROBE)app.found={name,bad}
  if(!phone)return
  const old=app.devices[phone];let next=addScreen(old,id,{name,bad},cost,appeared.at)
  if(!next.screens[PROBE])next=addScreen(next,PROBE,{name:'検査用の画面',bad:tryOut()},0,appeared.at)
  if(JSON.stringify({...old,at:0,cost:0,load:0,size:''})!==JSON.stringify({...next,at:0,cost:0,load:0,size:''})){app.devices={...app.devices,[phone]:next};keepDevice(phone,next)}}})
 watch<Said>('talk',all=>app.said=Object.entries(all).map(([id,s])=>({...s,id})).sort((a,b)=>a.at-b.at))
 watch<Mix>('mixes',all=>elsewhere(()=>app.mixes=Object.entries(all).map(([id,m])=>({...m,id}))))
 watch<Order>('order',all=>elsewhere(()=>{if(all.now)app.order=all.now}));
 setInterval(()=>app.clock=Date.now(),30000)
 watch<Goal>('goals',all=>elsewhere(()=>app.goals=Object.fromEntries((['product','harness'] as Of[]).filter(k=>usable(all[k])).map(k=>[k,all[k]]))))
 watch<Doing>('doing',all=>{app.doing=Object.fromEntries(Object.entries(all).filter(([,d])=>doingOk(d)));app.clock=Date.now()})
 watch<Remark>('remarks',all=>elsewhere(()=>app.remarks=all))
 setTimeout(()=>app.settled=true,3000)
 document.addEventListener('visibilitychange',()=>app.clock=Date.now())
 $effect(()=>{const left=app.said.filter(s=>s.page&&!s.reply&&!s.fail&&!s.handed&&!(s.id in app.live)&&app.clock-s.page>90000&&!resumed.has(s.id));if(app.settled&&left.length&&document.visibilityState==='visible')untrack(()=>{for(const s of left){resumed.add(s.id);respond(s)}})})
 // Changing the order: nothing is kept until the person saves it.
 // How many items were changed by someone else while home was being looked at. The place stays; the count leads to the first of them.
 // Everything the first screen needs is here before the page is built, so what comes after that is a change.
 begun=true
 // A page that is loaded again, for a new version or by the person, opens where they were. A link to one screen comes first.
 Promise.resolve().then(()=>{if(linked())return lift(0);const spot=lastSpot();if(spot){if(spot.kind==='product'||spot.kind==='harness')app.kind=spot.kind;if(spot.open&&(['goal','structure','session','history','review','changes','device'].includes(spot.open)||spot.open in REVIEW||app.v.item(spot.open)))go(spot.open)}else if(app.v.list.length)go('session');lift(spot&&spot.open===app.open?spot.y:0)})
 addEventListener('hashchange',linked)
 addEventListener('scroll',()=>{clearTimeout(later);later=window.setTimeout(stay1,300)},{passive:true});
 addEventListener('pagehide',stay1)
 $effect(()=>{app.open;app.kind;untrack(()=>setTimeout(stay1,60))})
}
