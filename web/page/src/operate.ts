// The use case behind every press: what the rules decided is kept first, and Claude is told only once the whole of it stands in the database. It decides nothing about an item or a goal, and holds no state: what is left goes back to whoever asked, who may hand it in again.
// The database takes one document at a time. So a press that changes several of them can stop halfway, and is then either finished (`finish`) or taken back (`back`).
// Its event is noted before anything else is written, and kept in the last write (`pending`, `list` of events/<id>). So whoever opens the page next can finish what was left (`halves`), and no event is there without what it tells of.
import {restOf,touchOf,withEvent,type Command,type Write} from './rules'
import {alike,laid} from './stored'
import type {Pending} from './format'
import {raw,once,say,keepSurely,type Said,type Wish} from './send'
/** `was` holds every document as it stood before, null where there was none. `left` is what is not kept yet, in the order it is written. */
export type Operation={c:Command;text:string;writes:Write[];left:Write[];was:{[path:string]:any}}
export const ofEvents=(path:string)=>path.startsWith('events/')
const TRIES=[0,500,1500],WAIT=8000
const rest=(ms:number)=>new Promise<void>(r=>setTimeout(r,ms))
/** An answer that never comes counts as a failure. */
const within=<T>(p:Promise<T>,late:T)=>Promise.race([p,rest(WAIT).then(()=>late)])
const read=(path:string)=>within(raw(path),undefined)
const applied=(d:any,w:Write)=>w.op==='delete'?null:w.op==='set'?w.data:laid(d,w.data)
const holds=(d:any,w:Write)=>w.op==='update'?!!d&&alike(d,laid(d,w.data)):alike(d,w.op==='delete'?null:w.data)
/** Writes that have not been answered yet: one that took too long may still arrive. */
const open=new Map<Promise<boolean>,string>()
const send=(w:Write)=>{const p=once(w);open.set(p,w.path);p.finally(()=>open.delete(p));return p}
/** Whether nothing can arrive any more at these places. */
const quiet=(paths:string[])=>within(Promise.all([...open].filter(([,at])=>paths.includes(at)).map(([p])=>p)).then(()=>true),false)
/** One document, tried three times. What was refused may still have arrived, so that the document itself is looked at. */
async function sure(w:Write):Promise<boolean>{
 for(const ms of TRIES){
  if(ms)await rest(ms)
  if(await within(send(w),false))return true
  const d=await read(w.path)
  if(d!==undefined&&holds(d,w))return true
 }
 return false
}
/** These documents as they are stored, or undefined where one of them cannot be read. */
async function all(paths:string[]):Promise<{[path:string]:any}|undefined>{
 for(const ms of TRIES){
  if(ms)await rest(ms)
  const l=await Promise.all(paths.map(read))
  if(l.every(d=>d!==undefined))return Object.fromEntries(paths.map((p,n)=>[p,l[n]]))
 }
}
/** What the documents hold before the press. Undefined where one of them cannot be read: nothing is written then, since it could not be taken back. What an earlier press left halfway at the same place is finished first. */
export async function begin(c:Command):Promise<Operation|undefined>{
 const paths=touchOf(c);let was=await all(paths)
 const open=was&&paths.filter(p=>ofEvents(p)&&was![p]?.pending)
 if(open?.length){for(const p of open)if(!await complete(p.slice(7),was![p].pending))return;was=await all(paths)}
 if(!was)return
 const writes=withEvent(c,was),{text}=c
 return{c,text,writes,left:writes,was}
}
/** Finishes what somebody left halfway: the writes that are still missing, then the event. */
async function complete(of:string,p:Pending):Promise<boolean>{
 const text=p.text??''
 const now=await all([...new Set(p.writes.map(w=>w.path))])
 return !!now&&!(await finish({c:{text,writes:[]},text,writes:[],left:restOf(of,p,now),was:{}})).left.length
}
/** Finishes an operation that still stands halfway in the database. Gives what Claude has not been told of it, or undefined where nothing was left. */
export async function halves(of:string):Promise<string|undefined>{
 const p:Pending|undefined=(await read('events/'+of))?.pending
 return p&&await complete(of,p)?p.text:undefined
}
/** Keeps what is left. It stops at the first one that cannot be kept, so that no more than needed has to be taken back. */
export async function finish(o:Operation):Promise<Operation>{
 let left=o.left
 while(left.length&&await sure(left[0]))left=left.slice(1)
 return{...o,left}
}
/** Which documents somebody else has changed since, among those this press still has to write. How far a work is changes all the time and is only ended here, so it is no news. */
export async function moved(o:Operation):Promise<string[]>{
 const paths=[...new Set(o.left.map(w=>w.path))].filter(p=>!p.startsWith('doing/')&&!ofEvents(p)&&!o.writes.slice(0,o.writes.length-o.left.length).some(w=>w.path===p)),now=await Promise.all(paths.map(read))
 return paths.filter((p,n)=>now[n]!==undefined&&!alike(now[n],o.was[p])&&!o.left.some(w=>w.path===p&&holds(now[n],w)))
}
/** Takes back what has been kept, the last one first, and with it what counted as not kept but has arrived after all. A document that somebody has changed since stays as it is. `ok` is false where one could not be taken back, and `kept` names those that were changed. Events are never taken away: only the note that one was coming is. Where the event has arrived after all, everything has, and it is `done`. */
export async function back(o:Operation):Promise<{ok:boolean;done?:boolean;kept:string[]}>{
 const kept:string[]=[],end=o.writes.at(-1)!,n=o.writes.length-o.left.length,paths=[...new Set(o.writes.slice(0,n+1).map(w=>w.path))]
 if(!await quiet(paths))return{ok:false,kept}
 if(ofEvents(end.path)){const d=await read(end.path);if(d===undefined)return{ok:false,kept};if(d&&holds(d,end))return{ok:true,done:true,kept}}
 const after=(path:string,upTo:number)=>o.writes.slice(0,upTo).filter(w=>w.path===path).reduce(applied,o.was[path])
 for(const path of paths.reverse()){
  const was=o.was[path],now=await read(path)
  if(now===undefined)return{ok:false,kept}
  if(ofEvents(path)){if(now?.pending&&!await sure(!was&&!Object.keys(now.list??{}).length?{op:'delete',path}:{op:'update',path,data:{pending:null}}))return{ok:false,kept};continue}
  if(alike(now,was))continue
  if(!path.startsWith('doing/')&&!alike(now,after(path,n))&&!alike(now,after(path,n+1))){kept.push(path);continue}
  if(!await sure(was?{op:'set',path,data:was}:{op:'delete',path}))return{ok:false,kept}
 }
 return{ok:true,kept}
}
/** Keeps what follows without anything being told to Claude. */
export const keep=async(writes:Write[])=>!(await finish({c:{text:'',writes},text:'',writes,left:writes,was:{}})).left.length
/** The same for a command with its event. What can't be kept whole is taken back. */
export async function keepWhole(c:Command):Promise<Write[]|undefined>{
 const o=await begin(c);if(!o)return
 const end=await finish(o)
 return !end.left.length||(await back(end)).done?o.writes:undefined
}
/** A wish the person sent, with its event. */
const wish=(id:string,w:Omit<Wish,'id'>)=>keepWhole({text:'',writes:[{op:'set',path:'wishes/'+id,data:w}],event:{at:w.at,kind:'wish',by:'person',via:'page',of:id}})
const UNKEPT='保存できませんでした。もう一度押してください。'
/** A wish that names its own subject, kept with the others until it is sorted. `unsent` is why Claude has not been told of it. */
export async function ask(text:string,w:Omit<Wish,'id'>,el:Element):Promise<{bad:string;unsent:string}>{
 return await wish('m'+w.at,w)?{bad:'',unsent:await say(text,el)}:{bad:UNKEPT,unsent:''}
}
/** The person passes one line on to the thread: a wish to be organised, or a message Claude inside the page could not answer. */
export async function hand(s:Said,el:Element):Promise<string>{
 // A wish stands in the list of wishes before it is sent, with what it is about: a conversation that was not told finds it there. Sent again, it is the same one.
 if(s.request&&!await wish(s.id,{at:s.at,said:s.said,...(s.of?{of:s.of}:{})}))return UNKEPT
 const bad=await say(s.request?`${s.about?`「${s.about}」への`:''}要望「${s.request}」を${s.of&&/^[A-Z]+-/.test(s.of)?'このアイテムの案に含めて':'アイテムに整理して'}ください：${s.said}${s.reply?`\n\n画面内のClaudeが理解した内容：${s.reply}`:''}`:(s.about?`「${s.about}」について：`:'')+s.said,el); if(bad) return bad
 await keepSurely(s.id,{handed:Date.now()})
 return ''
}
