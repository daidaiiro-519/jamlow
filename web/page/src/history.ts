// Every adoption so far, the newest first: which plan was adopted, which ones were not, and what became of it. Read from what happened to the items (`kind` of each event); nothing is stored for it.
import {planOf} from './plan'
import type {Moment} from './rules'
import type {Words} from './words'
type Plan={name:string;out:string}
export type Adoption={key:string;id:string;title:string;art:number;at:number;plan:Plan;others:Plan[];end:string;endAt:number;undoneAt:number;back:Moment[];reason:string}
type Source={id:string;title:string;art:number;words?:Words;past:Moment[];answer?:string;state:string}
const CHANGED='別の案に変更', UNDONE='採用の取り消し'
export function adoptions(items:Source[]):Adoption[]{
 return items.flatMap(({id,title,art,words:w,past,answer,state})=>{
  if(!w)return[] // its plans have not come yet
  const starts=past.flatMap((p,n)=>p.kind==='adopt'?[n]:[])
  return starts.map((n,k):Adoption=>{
   const last=k===starts.length-1, own=past.slice(n+1,starts[k+1]), p=past[n]
   // The words of an adoption can have been put right since; the newest one is always the plan the item holds now.
   const a=(p.plan?planOf(w,p.plan):undefined)??w.answers.find(a=>a.said===p.said)??(last?planOf(w,answer):undefined)
   const done=own.findLast(p=>p.kind==='accept'), undone=own.find(p=>p.kind==='reopen')
   return{key:id+p.id,id,title,art,at:p.at,plan:{name:a?.name??p.plan??p.said??'',out:a?.out??''},others:w.answers.filter(x=>x!==a).map(({name,out})=>({name,out})),
    end:undone?UNDONE:!last?CHANGED:done?'受け入れ':state,endAt:done?.at??0,undoneAt:undone?.at??0,back:own.filter(p=>p.kind==='refuse'),reason:p.reason??''}
  })
 }).sort((a,b)=>b.at-a.at)
}
