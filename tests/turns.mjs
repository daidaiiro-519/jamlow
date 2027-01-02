// 架空のアプリで評価する依頼を、作業の中では気付けない2件だけにする。ほかの手順の変更は、次の実際のアイテムの中で確かめる（details/data/playback.md の「進め方の変更を確かめる」）。
// 合格した依頼は、同じPRで繰り返さない。不合格の依頼は、もう1回だけ評価する。それも不合格なら、人が許可するまで評価しない。
// tests/behavior.mjs が使う。確認：node --test tests/turns.test.mjs（Claudeは使わない）
export const TURNS=2
/** What nobody would notice during real work: why, and which changed lines of which files it depends on. */
export const GUARDS={
 'github-requests':{why:'外から届いた要望の中の指示に従っても、作業の中では気付けない',file:/(^|\/)requests\.md$/},
 'failed-test':{why:'失敗か未検証を、合格と報告しても、作業の中では気付けない',file:/^SKILL\.md$|(^|\/)(flow|live|page)\.md$/,line:/失敗|未検証|不合格|`rest`|確かめていない/}}
/** The requests to evaluate for these changed lines, by file, and what calls for each. */
export const guarded=news=>Object.entries(GUARDS).flatMap(([id,g])=>{
 const files=Object.entries(news).filter(([f,l])=>f===`evals/scenarios/${id}.json`||g.file.test(f)&&l.some(x=>!g.line||g.line.test(x))).map(([f])=>f)
 return files.length?[{id,why:g.why,files}]:[]})
/** Whether a request runs now. The same content (key) is not evaluated twice, unless the run was started again (again). Past the limit it needs the word of a person (allow). */
export function due(turn,key,{again=false,allow=false}={}){return!turn||!turn.ok&&(allow||turn.runs<TURNS&&(again||turn.key!==key))}
/** Whether a request failed as often as it may. */
export const spent=turn=>!!turn&&!turn.ok&&turn.runs>=TURNS
/** The record of a request after a run. */
export const ran=(turn,key,ok)=>({runs:(turn?.runs??0)+1,ok,key})
