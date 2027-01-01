// What Claude is working on right now, one document for each work: `doing/product` and `doing/harness` for a goal's next draft, else the id of the item or the wish.
// Claude writes it before each stage begins, never afterwards, and takes it away with the result. The first stage of a goal's draft needs no document: it stands from the press on, so nothing waits for Claude to notice.
// `steps` are the names of the stages, `step` the one being worked on, `at` when the work began and `beat` when Claude last said so. `until` is when it will say so again, where that takes longer than usual; a `wait` with such a time is for something else than the person.
// How long a silence can last is told by the rules (rules.ts, standsOf), never here: every screen reads the same answer.
import type {Doing,Item} from './format'
import {standsOf,type Start} from './rules'
export type {Doing}
/** A work with the time at which the person last let it go on. */
export type Going=Doing&{asked?:number}
export const standOf=(d:Going,now:number)=>standsOf(d,now,d.asked)
export const doingOk=(d:any):d is Doing=>!!d&&Array.isArray(d.steps)&&d.steps.length>0&&d.steps[d.step]!==undefined&&typeof d.beat==='number'&&typeof d.at==='number'
/** The work that belongs to a press at `t`: work that began before it was for an earlier press; the clocks of the phone and of Claude can differ a little. */
export const since=(d:Doing|undefined,t:number)=>d&&d.at>=t-60000?d:undefined
export const GOAL_STEPS=['要望の確認','案の作成','画面に追加']
export const goalWorkName=(done:boolean)=>done?'次のゴール案を作成中':'達成条件の追加案を作成中'
/** What stands for a goal whose next draft is awaited, from the press on. */
export const goalWork=(t:number,d?:Doing):Doing=>since(d,t)??{steps:GOAL_STEPS,step:0,at:t,beat:t}
export const late=(d:Going,now:number)=>standOf(d,now).state==='stop'
const long=(ms:number,span='')=>{const m=Math.max(0,Math.floor(ms/60000));return m<60?`${m}分${span}`:`${Math.floor(m/60)}時間`}
/** Since when somebody waits. */
export const since1=(at:number,now:number)=>now-at<60000?'たった今':`${long(now-at)}前から`
/** What is known of its next word, or of the last one. */
export const ago=(d:Going,now:number)=>{const x=standOf(d,now);return x.state==='stop'?x.until?`予定を${long(now-x.until)}過ぎています`:`${long(now-x.since,'間')}、更新がありません`:x.until?`${new Date(x.until).toLocaleTimeString('ja-JP',{hour:'numeric',minute:'2-digit'})}ごろまで`:now-x.since<60000?'たった今更新':`${long(now-x.since)}前に更新`}
/** What the work is at: its stage, or what it waits for other than the person. */
export const taskOf=(d:Doing)=>d.wait?.until?`${d.wait.text}待ち`:d.steps[d.step]
/** The same in one line, for a row of a list. */
export const lineOf=(d:Going,now:number)=>`${taskOf(d)}・${ago(d,now)}`
type Working={id:string;stage:string;e?:Item;st?:{at?:number;note?:string;log?:{at:number;said:string}[]};start?:Start}
/** Adopted work that could begin, but nobody has begun it. */
export const unbegun=(at:number,now:number)=>`開始されていません・${long(now-at)}`
/** What the work waits for: something only the person can do, or their word before it begins or uses more than expected. */
export const waitOf=(i:Working,all:All,wishes:{id:string;at:number}[]=[]):{text:string;at:number}|undefined=>{if(!['wait','making','decided'].includes(i.stage))return;const o=i.e?.usage?.over;return o&&!o.ok?{text:'使用量が見込みを超えます。続行する場合は、ボタンを押してください。',at:o.at}:i.start?.ask?{text:i.start.ask,at:i.start.at}:asksOf(itemWork(i,all)??withAsked(i,wishes.map(w=>wishWork(w,all)).find(Boolean)))}
/** Whether the last word of a work was for the person, also once they say that it is done. */
export const forPerson=(d?:Doing)=>!!d?.wait&&!d.wait.until
/** What a work asks of the person, until they say that it is done. */
export const asksOf=(d?:Going)=>d&&standOf(d,d.beat).state==='you'?d.wait:undefined
/** Work without a word for too long, or that could have begun as long ago: where it stopped, and whether the person has already asked for it to go on. What was sent back counts from then. */
export const stopOf=(i:Working,all:All,now:number):{stage:string;at:number;asked:boolean}|undefined=>{if(waitOf(i,all))return
 const d=itemWork(i,all),back=Math.max(0,...(i.st?.log??[]).filter(p=>p.said==='差し戻し').map(p=>p.at)),at=i.stage==='making'&&!i.st?.note?Math.max(i.st?.at??0,back):i.start&&!i.start.on?.length&&!i.st?.note?Math.max(i.start.at,back):0
 if(!d&&!at)return
 const x=standOf(d??{steps:[],step:0,at,beat:at,asked:i.e?.asked},now)
 return x.state==='stop'?{stage:d?.steps[d.step]??'',at:x.since,asked:!!x.asked}:undefined}
type All={[id:string]:Doing}
/** The work with what the person said of its item: once they say that it is done, the silence counts from then. */
export const withAsked=(i:{e?:Item},d?:Doing):Going|undefined=>d&&{...d,asked:i.e?.asked}
/** Only an item Claude has to move on can be worked on, and one that was accepted until it is in the product: any other work left on it is over. */
export const itemWork=(i:{id:string;stage:string;e?:Item;st?:{at?:number;doneAt?:number}},all:All)=>['wait','making','decided'].includes(i.stage)||i.stage==='done'&&all[i.id]?.steps?.join()==='マージ'?withAsked(i,since(all[i.id],(i.stage==='done'?i.st?.doneAt:undefined)??i.st?.at??0)):undefined
export const wishWork=(w:{id:string;at:number},all:All)=>since(all[w.id],w.at)
export const draftWork=(k:string,g:{next?:unknown;done?:number|null;lack?:{at:number}|null}|undefined,all:All)=>{const t=g&&!g.next&&(g.done||g.lack?.at);return t?goalWork(t,all[k]):undefined}
