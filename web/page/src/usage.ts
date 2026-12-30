// What the finished work used, in tokens, as the page says it. Nothing is guessed: what was not measured is said to be so.
import type {Usage} from './format'
import type {Estimate} from './rules'
type Waste=NonNullable<Usage['waste']>
export const amount=(n:number)=>`約${Math.max(1,Math.round(n/10000)).toLocaleString('ja-JP')}万トークン`
export const part=(n:number,all:number)=>{const r=Math.min(100,n/all*100);return n&&r<1?'1%未満':`${n?'約':''}${Math.round(r)}%`}
export const KINDS={read:'同じファイルの読み直し',check:'変更のない検査の繰り返し',retry:'失敗した操作のやり直し',long:'長すぎる出力の読み込み'}
const sumOf=(w:Waste)=>w.read+w.check+w.retry+w.long
/** Items done in one work are one row: nobody knows what each of them used. */
export type Work={id:string;title:string;more:number;used?:number;reread?:number;waste?:number;estimate?:number;why?:string}
export type Spent={works:Work[];most:number;mean?:number;count:number;waste?:{n:number;used:number;kinds:{name:string;n:number}[]}}
/** `done` are the finished items, the newest first. Those from before anything was measured are left out. */
export function spentOf(done:{id:string;title:string;usage?:Usage}[],estimates:{[id:string]:Estimate}):Spent{
 const told=new Set<string>(),works:Work[]=[];let sum=0,count=0,noted=0;const each:Waste={read:0,check:0,retry:0,long:0}
 for(const{id,title,usage:u}of done){if(!u||told.has(id))continue
  const with1=u.used?(u.with??[]).filter(x=>x!==id):[];for(const x of[id,...with1])told.add(x)
  if(u.used){sum+=u.used;count+=with1.length+1}
  if(u.used&&u.waste){noted+=u.used;for(const k in each)each[k as keyof Waste]+=u.waste[k as keyof Waste]}
  const e=[id,...with1].map(x=>estimates[x]?.tokens??0),estimate=e.every(Boolean)?e.reduce((a,b)=>a+b,0):undefined
  works.push({id,title,more:with1.length,used:u.used,reread:u.reread,waste:u.waste&&sumOf(u.waste),estimate,why:u.why??u.over?.why})}
 return{works,most:Math.max(1,...works.flatMap(w=>[w.used??0,w.estimate??0])),mean:count?sum/count:undefined,count,waste:noted?{n:sumOf(each),used:noted,kinds:Object.entries(KINDS).map(([k,name])=>({name,n:each[k as keyof Waste]})).sort((a,b)=>b.n-a.n)}:undefined}
}
export const told=(s:Spent)=>s.works.length?{平均:s.mean&&`1件あたり${amount(s.mean)}（${s.count}件の実績）`,無駄な使用量:s.waste&&{割合:part(s.waste.n,s.waste.used),種類:Object.fromEntries(s.waste.kinds.map(k=>[k.name,k.n?amount(k.n):'なし']))},作業:s.works.map(w=>({名前:w.title+(w.more?`ほか${w.more}件`:''),実績:w.used?amount(w.used):'未計測',無駄の割合:w.used&&w.waste!==undefined?part(w.waste,w.used):'未計測',同じ会話の読み直し:w.reread&&amount(w.reread),見込み:w.estimate&&amount(w.estimate),超過の理由:w.why}))}:undefined
