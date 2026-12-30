// How often the person decides something, and how often a decision had to be made again: week by week, counted from what is already kept, so nobody has to note anything.
import type {Adoption} from './history'
import type {Remark} from './format'
import type {Principle} from './format-run'
export type Row={name:string;week:number;last:number;all:number}
export type Cause={key:string;id:string;title:string;art:number;what:'差し戻し'|'採用の取り消し';at:number;said:string}
/** `had` tells whether anything was there last week or before, so that a week before the first use does not read as zero. */
/** All the remarks a principle was made from. */
const remarksOf=(p:{from?:string;also?:string[]})=>[...p.from?[p.from]:[],...p.also??[]]
/** Whether both were made from the same remark. */
export const shares=(a:Principle,b:Principle)=>remarksOf(a).some(r=>remarksOf(b).includes(r))
/** What the person said more than once, counted before and after the last thing that was done about it. `steps` is all of it in the order of time. */
/** `late` are the times it was said again after that. */
export type Same={id:string;name:string;before:number;after?:number;late:number[];steps:{at:number;said?:string;fix?:string}[]}
export type Measure={rows:Row[];again:Row;back:Row;causes:Cause[];had:boolean;same:Same[]}
/** Monday, 0:00 where the person is. */
export function weekOf(t:number){const d=new Date(t);d.setHours(0,0,0,0);d.setDate(d.getDate()-(d.getDay()+6)%7);return d.getTime()}
/** How many of these times are in this week and in the last one. */
export const weeks=(all:number[],now:number)=>{const start=weekOf(now),before=weekOf(start-1);return{week:all.filter(t=>t>=start).length,last:all.filter(t=>t>=before&&t<start).length}}
/** What came back after it was dealt with stands first, then what was said most. Where a principle was made from it, the time the person added that one divides it, as on the screen of the principles. */
export function sameOf(remarks:{[id:string]:Remark},wishes:{id:string;at:number;said:string}[],kept:Principle[]=[]):Same[]{
 return Object.entries(remarks).flatMap(([id,r]):Same[]=>{
  const said=r.list.flatMap(l=>{const w=wishes.find(w=>w.id===l.wish);return w?[{at:w.at,said:l.said??w.said}]:[]}), p=kept.find(p=>remarksOf(p).includes(id)), fixes=[...r.fixes??[],...p?[{at:p.added!,text:`原則「${p.name}」を追加`}]:[]], last=p?.added??Math.max(0,...fixes.map(f=>f.at))
  const late=last?said.filter(s=>s.at>last).map(s=>s.at):[],after=late.length
  return said.length<2?[]:[{id,name:r.name,...last?{before:said.length-after,after}:{before:said.length},late,steps:[...said,...fixes.map(f=>({at:f.at,fix:f.text}))].sort((a,b)=>a.at-b.at)}]
 }).sort((a,b)=>(b.after??0)-(a.after??0)||b.before-a.before)
}
export function measure(adopted:Adoption[],wishes:{id:string;at:number;said:string}[],remarks:{[id:string]:Remark}={},now=Date.now(),kept:Principle[]=[]):Measure{
 const start=weekOf(now)
 const row=(name:string,all:number[]):Row=>({name,...weeks(all,now),all:all.length})
 const causes=adopted.flatMap((a):Cause[]=>{const c=(what:Cause['what'],at:number,said='',n=0):Cause=>({key:a.key+what+n,id:a.id,title:a.title,art:a.art,what,at,said})
  return[...a.back.map((b,n)=>c('差し戻し',b.at,b.reason,n)),...(a.undoneAt?[c('採用の取り消し',a.undoneAt)]:[])]}).sort((x,y)=>y.at-x.at)
 const rows=[row('要望',wishes.map(w=>w.at)),row('採用',adopted.map(a=>a.at)),row('受け入れ',adopted.filter(a=>a.endAt).map(a=>a.endAt))]
 const same=sameOf(remarks,wishes,kept)
 return{rows,again:row('やり直し',causes.map(c=>c.at)),back:row('再発',same.flatMap(s=>s.late)),causes,same,had:[...wishes,...adopted].some(x=>x.at<start)}
}

/** What came back of the remark a principle was made from since the person added it. `due`: it was said again after `left`, when the person last left the principle as it is. */
export type Effect={before:number;after:number;again?:string;due:boolean}
export function effectOf(p:{from?:string;also?:string[];added?:number},same:Same[],left=0):Effect{
 const from=remarksOf(p),said=same.filter(r=>from.includes(r.id)).flatMap(r=>r.steps.filter(s=>s.said)).sort((a,b)=>a.at-b.at),late=said.filter(s=>s.at>(p.added??0))
 return{before:said.length-late.length,after:late.length,again:late.at(-1)?.said,due:(late.at(-1)?.at??0)>left}
}
