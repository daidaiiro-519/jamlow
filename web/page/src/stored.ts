// The stored data after a press, so that the screen follows it without waiting for the database. It decides nothing.
import type {Stored,Write} from './rules'
import type {Of} from './goal'
/** A document after an update: as in the database, only what is written changes, at every depth. */
export const laid=(d:any,w:any):any=>{if(!plain(w)||!plain(d))return w;const n={...d};for(const k in w)n[k]=laid(d[k],w[k]);return n}
const plain=(v:unknown)=>!!v&&typeof v==='object'&&!Array.isArray(v)
export function after<S extends Stored>(s:S,writes:Write[]):S{
 const n={...s}
 for(const {op,path,data} of writes){const [c,id]=path.split('/'),mix=(o:any)=>op==='set'?data:{...o,...data}
  if(c==='answers')n.sent={...n.sent,[id]:mix(n.sent[id])}
  else if(c==='items')n.entries=n.entries.some(e=>e.id===id)?n.entries.map(e=>e.id===id?{...mix(e),id}:e):op==='set'?[...n.entries,{...data,id}]:n.entries
  else if(c==='goals')n.goals={...n.goals,[id]:mix(n.goals[id as Of])}
  else if(c==='mixes')n.mixes=n.mixes?.map(m=>m.id===id?mix(m):m)
  else if(c==='wishes')n.wishes=n.wishes?.map(w=>w.id===id?mix(w):w)
  else if(c==='doing')n.doing=op==='delete'?Object.fromEntries(Object.entries(n.doing??{}).filter(([k])=>k!==id)):{...n.doing,[id]:mix(n.doing?.[id])}
  else if(c==='order')n.order=mix(n.order)
  else if(c==='events')n.events={...n.events,[id]:laid(op==='set'?undefined:n.events?.[id],data)}
  else if(path==='product/update')n.update=mix(n.update)
  else if(path==='product/security')n.security=mix(n.security)
  else if(path==='product/principles')n.principles=mix(n.principles)
  else if(path==='product/playback')n.playback=mix(n.playback)}
 return n
}
/** One document as this screen holds it. */
export function onScreen(s:Stored,path:string):any{const[c,id]=path.split('/');return({answers:s.sent[id],items:s.entries.find(e=>e.id===id),goals:s.goals[id as Of],mixes:s.mixes?.find(m=>m.id===id),wishes:s.wishes?.find(w=>w.id===id),doing:s.doing?.[id],order:s.order.ids.length?s.order:undefined,product:id==='update'?s.update:id==='security'?s.security:id==='principles'?s.principles:id==='playback'?s.playback:undefined} as{[c:string]:any})[c]}
/** The same content. That somebody has looked at it, and its id, are no content. */
export const alike=(a:any,b:any)=>flat(a)===flat(b)
const flat=(o:any)=>JSON.stringify(o??null,(k,v)=>['seen','id'].includes(k)?undefined:v&&typeof v==='object'&&!Array.isArray(v)?Object.fromEntries(Object.entries(v).sort(([a],[b])=>a<b?-1:1)):v)
