// What Claude is working on right now, one document for each work: `doing/product` and `doing/harness` for a goal's next draft, else the id of the item or the wish.
// Claude writes it before each stage begins, never afterwards, and takes it away with the result. The first stage of a goal's draft needs no document: it stands from the press on, so nothing waits for Claude to notice.
// `steps` are the names of the stages, `step` the one being worked on, `at` when the work began and `beat` when Claude last said so.
import type {Doing,Item} from './format'
import type {Start} from './rules'
export type {Doing}
/** After this long without a word the page says so, instead of going on as if the work moved. */
export const QUIET=10*60000
export const doingOk=(d:any):d is Doing=>!!d&&Array.isArray(d.steps)&&d.steps.length>0&&d.steps[d.step]!==undefined&&typeof d.beat==='number'&&typeof d.at==='number'
/** The work that belongs to a press at `t`: work that began before it was for an earlier press; the clocks of the phone and of Claude can differ a little. */
export const since=(d:Doing|undefined,t:number)=>d&&d.at>=t-60000?d:undefined
export const GOAL_STEPS=['要望の確認','案の作成','画面に追加']
export const goalWorkName=(done:boolean)=>done?'次のゴール案を作成中':'達成条件の追加案を作成中'
/** What stands for a goal whose next draft is awaited, from the press on. */
export const goalWork=(t:number,d?:Doing):Doing=>since(d,t)??{steps:GOAL_STEPS,step:0,at:t,beat:t}
export const late=(d:Doing,now:number)=>now-d.beat>QUIET
const long=(ms:number,span='')=>{const m=Math.max(0,Math.floor(ms/60000));return m<60?`${m}分${span}`:`${Math.floor(m/60)}時間`}
/** Since when somebody waits. */
export const since1=(at:number,now:number)=>now-at<60000?'たった今':`${long(now-at)}前から`
export const ago=(d:Doing,now:number)=>late(d,now)?`${long(now-d.beat,'間')}、更新がありません`:now-d.beat<60000?'たった今更新':`${long(now-d.beat)}前に更新`
/** The same in one line, for a row of a list. */
export const lineOf=(d:Doing,now:number)=>`${d.steps[d.step]}・${ago(d,now)}`
type Working={id:string;stage:string;e?:Item;st?:{at?:number;note?:string;log?:{at:number;said:string}[]};start?:Start}
/** Adopted work that could begin, but nobody has begun it. */
export const unbegun=(at:number,now:number)=>`開始されていません・${long(now-at)}`
/** What the work waits for: something only the person can do, or their word before it begins or uses more than expected. */
export const waitOf=(i:Working,all:All,wishes:{id:string;at:number}[]=[]):{text:string;at:number}|undefined=>{if(!['wait','making','decided'].includes(i.stage))return;const o=i.e?.usage?.over;return o&&!o.ok?{text:'使用量が見込みを超えます。続行する場合は、ボタンを押してください。',at:o.at}:i.start?.ask?{text:i.start.ask,at:i.start.at}:asksOf(i,itemWork(i,all)??wishes.map(w=>wishWork(w,all)).find(Boolean))}
/** What a work asks of the person, until they say that it is done. */
export const asksOf=(i:{e?:Item},d?:Doing)=>d?.wait&&(i.e?.asked??0)<=d.wait.at?d.wait:undefined
/** Work without a word for too long, or that could have begun as long ago: where it stopped, and whether the person has already asked for it to go on. What was sent back counts from then. */
export const stopOf=(i:Working,all:All,now:number):{stage:string;at:number;asked:boolean}|undefined=>{if(waitOf(i,all))return
 const d=itemWork(i,all),back=Math.max(0,...(i.st?.log??[]).filter(p=>p.said==='差し戻し').map(p=>p.at)),at=d?d.beat:i.stage==='making'&&!i.st?.note?Math.max(i.st?.at??0,back):i.start&&!i.start.on?.length&&!i.st?.note?Math.max(i.start.at,back):now
 return now-at>QUIET?{stage:d?.steps[d.step]??'',at,asked:askedOf(i,at,now)}:undefined}
/** Whether the person has asked for work that stopped at `at` to go on, not long ago. */
export const askedOf=(i:Working,at:number,now:number)=>(i.e?.asked??0)>at&&now-i.e!.asked!<=QUIET
type All={[id:string]:Doing}
/** Nobody works while the person is asked for something: once they say that it is done, the silence counts from then. */
export const toldTo=(i:{e?:Item},d?:Doing)=>{const t=i.e?.asked??0;return d?.wait&&t>d.wait.at&&t>d.beat?{...d,beat:t}:d}
/** Only an item Claude has to move on can be worked on. */
export const itemWork=(i:{id:string;stage:string;e?:Item;st?:{at?:number}},all:All)=>['wait','making','decided'].includes(i.stage)?toldTo(i,since(all[i.id],i.st?.at??0)):undefined
export const wishWork=(w:{id:string;at:number},all:All)=>since(all[w.id],w.at)
export const draftWork=(k:string,g:{next?:unknown;done?:number|null;lack?:{at:number}|null}|undefined,all:All)=>{const t=g&&!g.next&&(g.done||g.lack?.at);return t?goalWork(t,all[k]):undefined}
