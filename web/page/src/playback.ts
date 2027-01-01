// The words and the numbers of a look back (product/playback), which internal/rules/playback.go makes.
import type {Playback} from './format'
export const KINDS:{[k:string]:string}={good:'良かった',bad:'だめだった',see:'気づいた'}
/** What is counted, and in what: as `measures` in the rules. */
export const UNITS:{[k:string]:[string,string]}={requests:['応答の回数','回'],tokens:['使用量','万トークン'],runs:['GitHubでの検証','回'],checks:['GitHubでの検証の使用量','万トークン'],returns:['差し戻し','回'],failures:['検証の失敗','件']}
export const count=(n:number,measure:string)=>{const u=UNITS[measure][1];return u==='万トークン'?`約${Math.max(1,Math.round(n))}${u}`:`${Math.round(n*10)/10}${u}`}
/** The mean of the works that have a number. */
export const mean=(t:NonNullable<Playback['tried']>)=>{const l=(t.tries??[]).flatMap(x=>x.n===undefined?[]:[x.n]);return l.length?count(l.reduce((a,b)=>a+b,0)/l.length,t.measure):'データなし'}
