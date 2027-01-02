// 1つのPRで、どの依頼を評価するか。変更に関係が深い順に選び、合格した依頼は繰り返さない。不合格の依頼は、もう1回だけ評価する。それも不合格なら、人が許可するまで評価しない。
// tests/behavior.mjs が使う。確認：node --test tests/turns.test.mjs（Claudeは使わない）
export const LIMIT=3,TURNS=2
/** How closely each request belongs to the change. A line that only one request follows says more than one that all of them read. A new request comes first: nothing else has shown yet that it passes. */
export function closeness(lines,fresh=()=>false){const w={};for(const ids of lines)for(const id of ids)w[id]=(w[id]??0)+1/ids.length;for(const id in w)if(fresh(id))w[id]+=1e6;return w}
/** The requests of this PR: those chosen before stay chosen, and the closest ones fill the places left. */
export function choose(affected,weight,record={},limit=LIMIT){
 const kept=affected.filter(id=>record[id]),rest=affected.filter(id=>!record[id]).sort((a,b)=>(weight[b]??0)-(weight[a]??0)||(a<b?-1:1)),room=Math.max(0,limit-Object.keys(record).length)
 return{chosen:[...kept,...rest.slice(0,room)],left:rest.slice(room)}}
/** Whether a request runs now. The same content (key) is not evaluated twice, unless the run was started again (again). Past the limit it needs the word of a person (allow). */
export function due(turn,key,{again=false,allow=false}={}){return!turn||!turn.ok&&(allow||turn.runs<TURNS&&(again||turn.key!==key))}
/** Whether a request failed as often as it may. */
export const spent=turn=>!!turn&&!turn.ok&&turn.runs>=TURNS
/** The record of a request after a run. */
export const ran=(turn,key,ok)=>({runs:(turn?.runs??0)+1,ok,key})
