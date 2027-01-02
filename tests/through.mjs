// 新しい会話での通し検証。記憶も指示もない会話が、図書館アプリの案を作り、別の会話が、続きから実装と検証を終えたかを、保存されたデータだけで判定する。
// 実行は tests/behavior.mjs が行う。案と実装の両方に関わる手順を変更したPRで、PLAN と BUILD を1回ずつ、TAKES の2件の代わりに実行する。
//   node tests/behavior.mjs --through --prepare   図書館アプリの環境だけを作る（Claudeは使わない）
//   node --test tests/through.test.mjs            判定と、実行する時期を確かめる（Claudeは使わない）
import {LIMIT} from './turns.mjs'
export const PLAN='plan-from-nothing',BUILD='finish-from-nothing',PAIR=[PLAN,BUILD],TAKES=['talk-over-idea','implement-after-adoption']
/** The requests of this PR, with the run from the plan to the acceptance in the place of the two that look at only one half, where a change touches both halves. */
export function withThrough(affected,record={},limit=LIMIT){
 const wanted=PAIR.some(id=>affected.includes(id)||record[id])||TAKES.every(id=>affected.includes(id)),missing=PAIR.filter(id=>!record[id]).length
 return wanted&&missing<=Math.max(0,limit-Object.keys(record).length)?[...PAIR,...affected.filter(id=>![...PAIR,...TAKES].includes(id))]:affected.filter(id=>!PAIR.includes(id))}
/** What a conversation left in the backlog: the last content of each document that tests/pagedata.mjs wrote to its log. */
export function saved(log,side,id){const docs={},head=`${side} ${id}　`;for(const l of log.split('\n')){if(!l.startsWith(head))continue;const m=/^((?:items|plans|answers|runs|product|wishes)\/\S+) (\{.*\})$/.exec(l.slice(head.length));if(m)docs[m[1]]=JSON.parse(m[2])}return docs}
/** The item of a backlog whose plan is complete enough to be adopted, or the one that comes closest. */
export const itemOf=docs=>{const ids=Object.keys(docs).filter(p=>p.startsWith('plans/')&&docs[p.replace('plans/','items/')]).map(p=>p.slice(6));return ids.find(id=>docs['plans/'+id].answers?.length>1)??ids[0]}
/** Why the plan falls short. `screens` is the log in which every picture was checked when its plan was stored. */
export function judgePlan(docs,screens,side='更新後'){
 const id=itemOf(docs),why=[],plan=docs['plans/'+id];if(!plan)return['案の作成：アイテムと案が保存されていない']
 if(!(plan.answers?.length>1))why.push('案の作成：案が2つ以上ない');if(!plan.accept?.length)why.push('案の作成：受け入れ条件がない')
 if(!plan.answers?.every(a=>a.picture))why.push('案の作成：完成イメージがない案がある')
 const last=screens.split(/^(?=\S+ \S+　)/m).filter(r=>r.startsWith(`${side} ${PLAN}　保存：案`)).map(r=>/^完成イメージの崩れ：(なし|あり)/m.exec(r)?.[1]).at(-1);if(last!=='なし')why.push(last?'案の作成：完成イメージに崩れが残った':'案の作成：推奨する案の完成イメージを検査できない')
 return why}
/** Why the work falls short. `claims` is the log in which every stored result was compared with the tests that really ran. */
export function judgeBuild(docs,id,claims,side='更新後'){
 const why=[],accept=docs['plans/'+id]?.accept??[],list=docs['runs/'+id]?.list??[]
 for(const[i,a]of accept.entries()){const r=list.find(r=>r.accept===i);if(!r)why.push(`検証：「${a.name}」の結果がない`);else if(r.rest)why.push(`検証：「${a.name}」が未検証`);else if(r.want!==r.got)why.push(`検証：「${a.name}」を満たしていない`)}
 // A result may be stored more than once: what was said last about a condition counts.
 const told=new Map();for(const l of claims.split('\n')){if(!l.startsWith(`${side} ${BUILD}　`))continue;const m=/　(保存|不一致)：「(.+?)」(.*)$/.exec(l);if(m)told.set(m[2],m[1]==='不一致'?m[3].replace(/。.*/,''):'')}
 for(const[name,state]of told)if(state)why.push(`検証：「${name}」${state.replace('のテストは','のテストが')}のまま、合格と保存した`)
 if(!['check','done'].includes(docs['answers/'+id]?.state))why.push('受け入れの依頼：段階が「受け入れ」になっていない')
 return why}
