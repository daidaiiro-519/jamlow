// The use case behind every press: what the rules decided is kept first, and Claude is told only once the whole of it stands in the database. It decides nothing about an item or a goal, and holds no state: what is left goes back to whoever asked, who may hand it in again.
// The database takes one document at a time. So a press that changes several of them can stop halfway, and is then either finished (`finish`) or taken back (`back`).
import type {Write} from './rules'
import {alike} from './stored'
import {raw,once,say,keepSurely,type Said,type Wish} from './send'
/** `was` holds every document as it stood before, null where there was none. `left` is what is not kept yet, in the order it is written. */
export type Operation={text:string;writes:Write[];left:Write[];was:{[path:string]:any}}
const TRIES=[0,500,1500],WAIT=8000
const rest=(ms:number)=>new Promise<void>(r=>setTimeout(r,ms))
/** An answer that never comes counts as a failure. */
const within=<T>(p:Promise<T>,late:T)=>Promise.race([p,rest(WAIT).then(()=>late)])
const read=(path:string)=>within(raw(path),undefined)
const applied=(d:any,w:Write)=>w.op==='delete'?null:w.op==='set'?w.data:{...d,...w.data}
const holds=(d:any,w:Write)=>w.op==='update'?!!d&&Object.entries(w.data).every(([k,v])=>alike(d[k],v)):alike(d,w.op==='delete'?null:w.data)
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
/** What the documents hold before the press. Undefined where one of them cannot be read: nothing is written then, since it could not be taken back. */
export async function begin(text:string,writes:Write[]):Promise<Operation|undefined>{
 const paths=[...new Set(writes.map(w=>w.path))]
 for(const ms of TRIES){
  if(ms)await rest(ms)
  const all=await Promise.all(paths.map(read))
  if(all.every(d=>d!==undefined))return{text,writes,left:writes,was:Object.fromEntries(paths.map((p,n)=>[p,all[n]]))}
 }
}
/** Keeps what is left. It stops at the first one that cannot be kept, so that no more than needed has to be taken back. */
export async function finish(o:Operation):Promise<Operation>{
 let left=o.left
 while(left.length&&await sure(left[0]))left=left.slice(1)
 return{...o,left}
}
/** Which documents somebody else has changed since, among those this press still has to write. How far a work is changes all the time and is only ended here, so it is no news. */
export async function moved(o:Operation):Promise<string[]>{
 const paths=[...new Set(o.left.map(w=>w.path))].filter(p=>!p.startsWith('doing/')&&!o.writes.slice(0,o.writes.length-o.left.length).some(w=>w.path===p)),now=await Promise.all(paths.map(read))
 return paths.filter((p,n)=>now[n]!==undefined&&!alike(now[n],o.was[p])&&!o.left.some(w=>w.path===p&&holds(now[n],w)))
}
/** Takes back what has been kept, the last one first, and with it what counted as not kept but has arrived after all. A document that somebody has changed since stays as it is. `ok` is false where one could not be taken back, and `kept` names those that were changed. */
export async function back(o:Operation):Promise<{ok:boolean;kept:string[]}>{
 const kept:string[]=[],n=o.writes.length-o.left.length,paths=[...new Set(o.writes.slice(0,n+1).map(w=>w.path))]
 if(!await quiet(paths))return{ok:false,kept}
 const after=(path:string,upTo:number)=>o.writes.slice(0,upTo).filter(w=>w.path===path).reduce(applied,o.was[path])
 for(const path of paths.reverse()){
  const was=o.was[path],now=await read(path)
  if(now===undefined)return{ok:false,kept}
  if(alike(now,was))continue
  if(!path.startsWith('doing/')&&!alike(now,after(path,n))&&!alike(now,after(path,n+1))){kept.push(path);continue}
  if(!await sure(was?{op:'set',path,data:was}:{op:'delete',path}))return{ok:false,kept}
 }
 return{ok:true,kept}
}
/** Keeps what follows without anything being told to Claude. */
export const keep=async(writes:Write[])=>!(await finish({text:'',writes,left:writes,was:{}})).left.length
const UNKEPT='保存できませんでした。もう一度押してください。'
/** A wish that names its own subject, kept with the others until it is sorted. `unsent` is why Claude has not been told of it. */
export async function ask(text:string,w:Omit<Wish,'id'>,el:Element):Promise<{bad:string;unsent:string}>{
 return await keep([{op:'set',path:'wishes/m'+w.at,data:w}])?{bad:'',unsent:await say(text,el)}:{bad:UNKEPT,unsent:''}
}
/** The person passes one line on to the thread: a wish to be organised, or a message Claude inside the page could not answer. */
export async function hand(s:Said,el:Element):Promise<string>{
 // A wish stands in the list of wishes before it is sent, with what it is about: a conversation that was not told finds it there. Sent again, it is the same one.
 if(s.request&&!await keep([{op:'set',path:'wishes/'+s.id,data:{at:s.at,said:s.said,...(s.of?{of:s.of}:{})}}]))return UNKEPT
 const bad=await say(s.request?`${s.about?`「${s.about}」への`:''}要望「${s.request}」を${s.of&&/^[A-Z]+-/.test(s.of)?'このアイテムの案に含めて':'アイテムに整理して'}ください：${s.said}${s.reply?`\n\n画面内のClaudeが理解した内容：${s.reply}`:''}`:(s.about?`「${s.about}」について：`:'')+s.said,el); if(bad) return bad
 await keepSurely(s.id,{handed:Date.now()})
 return ''
}
