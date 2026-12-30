// Every adoption so far, the newest first: which plan was adopted, which ones were not, and what became of it. Read from the logs of the items; nothing is stored for it.
import {adoptedIn,pastOf,planOf} from './plan'
import type {Words} from './words'
import type {Past,Status} from './send'
type Plan={name:string;out:string}
export type Adoption={key:string;id:string;title:string;art:number;at:number;plan:Plan;others:Plan[];end:string;endAt:number;undoneAt:number;back:Past[];reason:string}
type Source={id:string;title:string;art:number;words?:Words;st?:Status;state:string}
const CHANGED='別の案に変更', UNDONE='採用の取り消し'
export function adoptions(items:Source[]):Adoption[]{
 return items.flatMap(({id,title,art,words:w,st,state})=>{
  if(!w)return[] // its plans have not come yet
  const log=pastOf(w,st), starts=log.flatMap((p,n)=>adoptedIn(p.said)?[n]:[])
  return starts.map((n,k):Adoption=>{
   const last=k===starts.length-1, own=log.slice(n+1,starts[k+1]), said=log[n].said
   // The words of an adoption can have been put right since; the newest one is always the plan the item holds now.
   const a=w.answers.find(a=>a.said===said)??(last?planOf(w,st?.answer):undefined)
   const done=own.findLast(p=>p.said==='受け入れ'), undone=own.find(p=>p.said==='採用待ちに戻す')
   return{key:id+n,id,title,art,at:log[n].at,plan:{name:a?.name??said,out:a?.out??''},others:w.answers.filter(x=>x!==a).map(({name,out})=>({name,out})),
    end:undone?UNDONE:!last?CHANGED:done?'受け入れ':state,endAt:done?.at??0,undoneAt:undone?.at??0,back:own.filter(p=>p.said==='差し戻し'),reason:log[n].reason??''}
  })
 }).sort((a,b)=>b.at-a.at)
}
