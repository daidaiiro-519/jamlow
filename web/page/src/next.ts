// What the person can do next on the screen that is open, in one place for every screen: the bar at the bottom (Next.svelte) shows it, and next.js checks that no screen with something to do is without its button.
import {app} from './state.svelte'
import {ask,go,openFrom,talkTo} from './go.svelte'
import {accept,goOn,pressGoal,resume} from './act.svelte'
import {step1} from './check.svelte'
import {named} from './doing'
import {sortOf} from './goal'
import {does,type Work} from './session'
import {actName} from './statuses'
type Act=(e:Event)=>void
const YOURS=actName('you')
/** `sends` tells that the press goes to Claude: it needs the connection, and waits for the press before it. */
export type Button={name:string;go:Act;sends?:boolean}
export type Next={small:string;text:string;main:Button;also?:Button}
const sends=(name:string,go:Act):Button=>({name,go,sends:true}),talk=():Button=>({name:'相談する',go:()=>talkTo(app.place)})
/** The same item twice never stands in the line: the first work is the one the button leads to, and how many wait is told beside it. */
function ofList(l:Work[],count=true):Next|null{
 const you=l.filter(w=>w.act==='you'),w=you[0],stuck=l.filter(w=>w.act==='stop'&&!w.asked),s=stuck[0],many=(name:string,n:number)=>count&&n>1?`${name} ${n}件`:name
 if(w)return{small:many(YOURS,you.length),text:w.title,main:w.to?{name:does[w.turn!]+'する',go:()=>{app.kind=w.kind;openFrom(w.to!)}}:{name:'会話で伝える',go:()=>{app.kind=w.kind;talkTo(w.kind)}}}
 return s?{small:many(s.state,stuck.length),text:s.title,main:sends((s.begin?'開始':'再開')+'を依頼',e=>resume(s.begin?'':s.task,e,s.id))}:null}
function ofGoal():Next|null{
 const g=app.goal!,sort=sortOf(g),d=app.drafting
 if(g.next)return sort==='fresh'?{small:YOURS,text:g.text?'次のゴール案':'ゴール案',main:sends('採用する',()=>ask('goal')),also:{name:'相談する',go:()=>talkTo(app.kind)}}
  :{small:YOURS,text:sort==='add'?'達成条件の追加案':'ゴールの変更案',main:sends(sort==='add'?'追加する':'変更案を採用',()=>ask('goal')),also:sends(sort==='add'?'追加しない':'変更しない',e=>pressGoal('decline',e))}
 if(app.v.ripe)return{small:YOURS,text:'ゴールを達成できましたか？',main:sends('達成した',e=>pressGoal('done',e)),also:sends('まだ足りない',e=>pressGoal('lack',e))}
 return d?.act==='you'?{small:d.state,text:d.for!,main:{name:'会話で伝える',go:()=>talkTo(app.kind)}}:null}
function ofItem():Next|null{
 const i=app.it!,w=app.work,small=named(w),over=i.e?.usage?.over
 if(app.ended||!w)return null
 if(w.turn==='操作'&&over&&!over.ok)return{small,text:'使用量が見込みを超えます',main:sends('続行する',goOn),also:talk()}
 if(w.turn==='操作'&&w.begin)return{small,text:'始めるときに押してください',main:sends('開始する',e=>resume('',e))}
 if(w.turn==='操作')return{small,text:'操作が終わったら伝えてください',main:sends('完了を伝える',e=>resume('',e)),also:talk()}
 if(app.v.testing.includes(i.id))return{small:YOURS,text:'メッセージを送信すると検証できます',main:{name:'送信して検証',go:()=>talkTo(app.place)}}
 if(w.act==='stop'&&!w.asked)return{small,text:w.begin?'まだ始まっていません':'作業が止まっています',main:sends((w.begin?'開始':'再開')+'を依頼',e=>resume(w.begin?'':w.task,e))}
 // The item whose result it uses is accepted first.
 if(i.stage==='check'&&w.act==='hold')return{small,text:w.for!,main:{name:'確認を始める',go:()=>step1(app.open,0)}}
 if(i.stage==='check'){const n=app.v.stops(app.open).length;return n?{small,text:`受け入れ条件${n}件の検証が終わりました`,main:{name:'確認を始める',go:()=>step1(app.open,0)}}:{small,text:i.title,main:sends('受け入れる',accept),also:sends('差し戻す',()=>ask('back'))}}
 return null}
/** Nothing where the bottom already holds an adoption, a check or an order to save, and where there is nothing to do: the entry for wishes stands there then. */
export function nextOf():Next|null{
 if(!app.asks)return null
 if(app.open==='session')return ofList(app.works)
 if(app.open==='goal')return app.goal?ofGoal():null
 if(app.it)return ofItem()
 if(app.open)return null
 // Home leads with the item that stands first on it; then comes what else waits in the same backlog. The door to the session counts both backlogs, so that no second number stands here.
 const l=app.works.filter(w=>w.kind===app.kind),i=app.v.lead,first=i&&l.find(w=>w.id===i.id&&w.act==='you')
 return ofList(first?[first,...l.filter(w=>w!==first)]:l,false)}
