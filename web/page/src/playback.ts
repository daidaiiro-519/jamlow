// The words and the numbers of a look back (product/playback), which internal/rules/playback.go makes.
import type {Felt,Line,Playback} from './format'
export const KINDS:{[k:string]:string}={good:'良かった',bad:'だめだった',see:'気づいた'}
/** What is counted, and in what: as `measures` in the rules. */
export const UNITS:{[k:string]:[string,string]}={requests:['応答の回数','回'],tokens:['使用量','万トークン'],runs:['GitHubでの検証','回'],checks:['GitHubでの検証の使用量','万トークン'],returns:['差し戻し','回'],failures:['検証の失敗','件']}
export const count=(n:number,measure:string)=>{const u=UNITS[measure][1];return u==='万トークン'?`約${Math.max(1,Math.round(n))}${u}`:`${Math.round(n*10)/10}${u}`}
/** The mean of the works that have a number. */
export const mean=(t:NonNullable<Playback['tried']>)=>{const l=(t.tries??[]).flatMap(x=>x.n===undefined?[]:[x.n]);return l.length?count(l.reduce((a,b)=>a+b,0)/l.length,t.measure):'データなし'}
/** What was said on the stage during the works looked back at, where it rests on the same data as a word of the look back: what happened, and what was answered. What an older version kept apart as `felt` counts as well. */
export function talksOf(items:{lines?:Line[];felt?:Felt[]}[],said:Playback['say'][number]):string[][]{
 const all=items.flatMap(e=>{const l:{line:Line|Felt;says:string[]}[]=[];for(const x of e.lines??[])if(x.data)l.push({line:x,says:[x.say]});else if(!x.pass)l.at(-1)?.says.push(x.say);return[...l,...(e.felt??[]).map(f=>({line:f,says:[f.say]}))]})
 const on=all.filter(({line:{data:d}})=>said.data.some(r=>r.kind===d!.kind&&r.id===d!.id&&(r.kind!=='check'||r.label===`作業中の検査：${d!.label}`))),same=on.filter(x=>x.line.kind===said.kind)
 return(same.length?same:on).slice(-2).map(x=>x.says)}
