import type {Structure,Made} from './structure'
import {draftOf} from './rules'
// The goals: one for the product (`goals/product`) and one for the harness (`goals/harness`). Before the first one is adopted a goal has no text and only a draft in `next`. How far it has got is never stored: it follows from the items' statuses.
// `next` is a change drafted by Claude; the goal itself changes only by the person's own press. `log` keeps every earlier goal.
// `next.said` is the conversation it comes from. `next.fresh` marks the draft of the goal after this one. `done` is when the person judged the goal achieved,
// `lack` what they said was still missing, `passed` the drafts they did not take.
/** How far one condition has got, from a real survey on `at`. `icon` is the outline of its picture, `parts` what there is in detail, `left` what remains, with its `item` once Claude has made one, in the backlog `kind`. */
// `map` is the picture of a condition, whose parts open; `structure` stands for the goal's own one (product/structure or product/harness), so that it is kept once.
// `hot` are the parts of it that the condition is about, `made` everything of that kind.
import type {Survey,Cond,Draft,Goal,GoalPast as Old} from './format'
export type {Survey,Cond,Draft,Goal,Old}
/** What the person can press on the goal's screen. */
export type Press='adopt'|'decline'|'done'|'lack'|'undo'
export const usable=(g?:Goal):g is Goal=>draftOf(g).usable
export type Of='product'|'harness'
export const goalName=(k:Of)=>k==='product'?'プロダクトゴール':'ハーネスのゴール'
const without=(a:Cond[],b:Cond[])=>a.filter(c=>!b.some(o=>o.name===c.name))
export const added=(g:Goal)=>(g.next?.conds??[]).filter(c=>draftOf(g).added.includes(c.name))
export const removed=(g:Goal)=>g.conds.filter(c=>draftOf(g).removed.includes(c.name))
/** What the draft is: the goal after this one, only more conditions, or a change of the goal itself. */
export const sortOf=(g:Goal):'fresh'|'add'|'change'|''=>draftOf(g).sort
/** Two readings of the goal that nothing has changed between. */
export const same=(a:Goal|null|undefined,b:Goal)=>!!a&&a.at===b.at&&a.text===b.text&&a.conds.length===b.conds.length&&a.next?.at===b.next?.at&&a.next?.text===b.next?.text&&(a.done??0)===(b.done??0)&&(a.lack?.at??0)===(b.lack?.at??0)
/** The conditions the screen speaks of: those of the next goal while it waits to be adopted, else the goal's own. */
export const facing=(g:Goal):Cond[]=>sortOf(g)==='fresh'?g.next!.conds??[]:g.conds
/** What happened to the goal, newest first. An achieved goal is listed on its own, not here. */
export const history=(g:Goal):{what:string;at:number;from?:number}[]=>[...(g.log??[]).flatMap((o,i,all)=>{const n=all[i+1]??g;if(o.done)return[];const more=without(n.conds,o.conds),less=without(o.conds,n.conds)
 return n.text!==o.text?[{what:o.text,at:o.until,from:o.at}]:[...more.map(c=>({what:`達成条件「${c.name}」を追加`,at:o.until})),...less.map(c=>({what:`達成条件「${c.name}」を削除`,at:o.until}))]}),
 ...(g.passed??[]).flatMap(p=>[...(p.text?[{what:`採用しなかった変更案：${p.text}`,at:p.at}]:[]),...(p.conds??[]).map(c=>({what:`達成条件「${c}」は追加せず`,at:p.at}))])].sort((a,b)=>b.at-a.at)
/** The parts of `b` that are not in `a`, taking what is the same from both ends. */
export function split(a:string,b:string):[string,string,string]{
 let i=0;while(i<a.length&&i<b.length&&a[i]===b[i])i++
 let j=0;while(j<a.length-i&&j<b.length-i&&a[a.length-1-j]===b[b.length-1-j])j++
 return[b.slice(0,i),b.slice(i,b.length-j),b.slice(b.length-j)]
}
