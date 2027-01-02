// The time of a work in words. What a work is at, and whether it goes on, waits or has stopped, is decided by the rules (rules.ts, Situation), never here: every screen reads the same answer.
// What is stored of it: one document for each work, `doing/product` and `doing/harness` for a goal's next draft, else the id of the item or the wish. Claude writes it before each stage begins, never afterwards, and takes it away with the result.
import type {Doing} from './format'
import type {Situation} from './rules'
export type {Doing}
export const doingOk=(d:any):d is Doing=>!!d&&Array.isArray(d.steps)&&d.steps.length>0&&d.steps[d.step]!==undefined&&typeof d.beat==='number'&&typeof d.at==='number'
const long=(ms:number,span='')=>{const m=Math.max(0,Math.floor(ms/60000));return m<60?`${m}分${span}`:`${Math.floor(m/60)}時間`}
/** Since when somebody waits. */
export const since1=(at:number,now:number)=>now-at<60000?'たった今':`${long(now-at)}前から`
/** What is known of its next word, or of the last one. */
export const ago=({act,since=0,until}:Situation,now:number)=>act==='stop'?until?`予定を${long(now-until)}過ぎています`:`${long(now-since,'間')}、更新なし`:until?`${new Date(until).toLocaleTimeString('ja-JP',{hour:'numeric',minute:'2-digit'})}ごろまで`:act!=='play'?'':now-since<60000?'たった今更新':`${long(now-since)}前に更新`
/** Why it is like that: what is asked of the person, what it waits for, or the step it is at. */
export const reasonOf=(x:Situation,now:number)=>x.act==='you'?x.for!:[x.act==='play'?x.task:x.for,ago(x,now)].filter(Boolean).join('・')
/** Where it stands in one word, and what goes on with the reason, for a row of a list. */
export const named=(x?:Situation)=>[x?.status,x?.state].filter(Boolean).join('・')
export const saysOf=(x:Situation,now:number)=>[x.state,reasonOf(x,now)].filter(Boolean).join('：')
