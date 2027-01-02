// What is played on the stage of the session for one work: the conversation of the six (work.talk, kept in doing and then in the item; its rules are in internal/rules/conversation.go) and the words of the person between them, word for word and in the order they came.
import type {Line} from './format'
import type {Entry,Status,Wish} from './send'
import type {Doing} from './doing'
import type {Moment} from './rules'
import {ago,named,reasonOf} from './doing'
import type {Member,Work} from './session'
export type Said='要望'|'採用'|'差し戻し'|'受け入れ'
/** One thing said. The person's own carries what they did with it; `head` is one that tells what happened, and begins a talk. */
export type Event={who:Member|'you';to?:Member;say:string;what?:Said;look?:'sad'|'joy';head?:boolean;at:number}
/** A work on a ticket: one that goes on, or one that was accepted a moment ago. */
export type Ticket=Omit<Work,'act'>&{act:Work['act']|'done'}
/** How long an acceptance is shared on the stage. */
export const RECENT=600000
/** `past` is what happened to an item. */
type From={wishes:Wish[];sent:{[id:string]:Status};entries:Entry[];doing:{[id:string]:Doing};past:(id:string)=>Moment[]}
export function eventsOf(id:string,{wishes,sent,entries,doing,past}:From):Event[]{
 const e=entries.find(x=>x.id===id),l:Event[]=[],add=(what:Said,say:string,at:number)=>{if(say.trim())l.push({who:'you',what,say:say.trim(),at})}
 // What other people sent through GitHub is not the person's word.
 for(const w of wishes)if(!w.off&&!w.issue&&(w.id===id||w.of===id||e?.from?.some(f=>f.wish===w.id)))add('要望',w.said,w.at)
 for(const p of past(id)){
  if(p.kind==='refuse')add('差し戻し',p.reason??'',p.at)
  else if(p.kind==='accept')add('受け入れ',`「${e?.title??''}」を受け入れ`,p.at)
  else if(p.kind==='adopt')add('採用',`「${p.plan??sent[id]?.answer??''}」を採用`,p.at)}
 // What the works on other items hand over to this one belongs to its talk too.
 const lines:Line[]=[...(e?.lines??[]),...(doing[id]?.lines??[]),...wishes.filter(w=>w.of===id).flatMap(w=>doing[w.id]?.lines??[]),...entries.filter(x=>x.id!==id).flatMap(x=>[...(x.lines??[]),...(doing[x.id]?.lines??[])]).filter(x=>x.pass?.to.some(to=>to===id||entries.some(t=>t.id===to&&t.merged?.into===id)))]
 return[...l,...lines.map(x=>({who:x.who,to:x.to,say:x.say,look:x.look,head:!!(x.data||x.pass),at:x.at}))].sort((a,b)=>a.at-b.at)}
/** Where the play begins: with the last three, and with the whole of the talk that the first of them belongs to, since an answer alone says nothing. */
export const startOf=(l:Event[])=>{const n=Math.max(0,l.length-3);for(let i=n;i>n-3&&l[i]&&l[i].who!=='you';i--)if(l[i].head)return i;return n}
/** Everything stops when a result is sent back, until its work goes on. */
export const stopped=(l:Event[],n:number,w?:Ticket)=>l[n]?.what==='差し戻し'&&(n<l.length-1||w?.act!=='play')
/** All six share only an acceptance, never a step on the way to it. */
export const joyful=(x:Event|undefined,now:number,w?:Ticket)=>!!x&&now-x.at<RECENT&&(x.what==='受け入れ'||x.look==='joy'&&w?.act==='done')
/** Whether the work goes badly: the last thing said was sad, or it was sent back and nobody has answered yet. */
export const badly=(l:Event[])=>l.at(-1)?.look==='sad'||l.at(-1)?.what==='差し戻し'
/** Whether it was sent back, and nobody has gone on yet. */
export const returned=(w:Ticket,l:Event[])=>w.act==='hold'&&!!w.begin&&l.at(-1)?.what==='差し戻し'
/** The tickets: first what waits for the person, then what goes badly, then the newest. Work that only waits to be begun has one where it was sent back, or where the person said something a moment ago. */
export function ticketsOf(works:Work[],from:From,now:number):Ticket[]{
 const rank=(w:Ticket)=>w.act==='you'?0:w.act==='stop'||badly(eventsOf(w.id,from))?1:2
 const done:Ticket[]=from.entries.flatMap(e=>{const s=from.sent[e.id],p=from.past(e.id).findLast(p=>p.by==='person');return s?.state==='done'&&!works.some(w=>w.id===e.id)&&p?.kind==='accept'&&now-p.at<RECENT?[{id:e.id,who:'jam',act:'done',state:'',title:e.title,status:'完了',task:'',since:p.at,kind:e.kind} as Ticket]:[]})
 return[...works.filter(w=>{if(w.act!=='hold'||!w.begin)return true;const x=eventsOf(w.id,from).at(-1);return!!x&&(x.what==='差し戻し'||now-x.at<RECENT)}),...done].map(w=>({w,r:rank(w)})).sort((a,b)=>a.r-b.r||newest(a.w,b.w)).map(x=>x.w)}
const newest=(a:Ticket,b:Ticket)=>(b.since??0)-(a.since??0)
/** The work on the stage at first: the one that moved last. */
export const firstOf=(l:Ticket[])=>[...l].sort((a,b)=>+(b.act==='play'||b.act==='done')-+(a.act==='play'||a.act==='done')||newest(a,b))[0]
/** The works the stage shows in turn: those that go on or have stopped. What waits for the person has its own button, and comes in only where nothing else is there. */
export const roundOf=(l:Ticket[])=>{const r=l.filter(w=>w.act!=='you');return r.length?r:l}
/** What the sign over the stage says of a work: where it stands, with the time or what it waits for. */
export const signOf=(w:Ticket,now:number)=>{const why=w.act==='done'||w.act==='you'?'':(w.act==='hold'?reasonOf:ago)(w as Work,now);return named(w as Work)+(why?`（${why}）`:'')}
/** While nothing goes on the six take a break. These words were written beforehand and speak of no work. */
export const BREAK:Event[]=([['jam','dig','次の曲、何がいいかな？'],['dig','jam','弦を替えてからね'],['mix','jam','お茶でも、いかがですか？'],['flow','live','バチ、いい音だ'],['live','flow','マイクも、ピカピカ！'],['tune','live','音、合ってるね']] as [Member,Member,string][]).map(([who,to,say])=>({who,to,say,at:0}))
export const since=(at:number,now:number)=>{const m=Math.max(0,Math.floor((now-at)/60000));return m<1?'たった今':m<60?`${m}分前`:m<1440?`${Math.floor(m/60)}時間前`:`${Math.floor(m/1440)}日前`}
