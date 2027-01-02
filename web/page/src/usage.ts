// What the finished work used, in tokens, as the page says it. Nothing is guessed: what was not measured is said to be so.
import type {Usage} from './format'
import type {Amount,Estimate,Load,Pace,Paces,Usual} from './rules'
type Waste=NonNullable<Usage['waste']>
export const amount=(n:number)=>`約${Math.max(1,Math.round(n/10000)).toLocaleString('ja-JP')}万トークン`
export const part=(n:number,all:number)=>{const r=Math.min(100,n/all*100);return n&&r<1?'1%未満':`${n?'約':''}${Math.round(r)}%`}
export const KINDS={read:'同じファイルの読み直し',check:'変更のない検査の繰り返し',retry:'失敗した操作のやり直し',long:'長すぎる出力の読み込み'}
const sumOf=(w:Waste)=>w.read+w.check+w.retry+w.long
/** Items done in one work are one row: nobody knows what each of them used. */
export type Work={id:string;load?:Load;time?:Pace;needed?:string;unknown?:string;title:string;more:number;used?:number;reread?:number;waste?:number;estimate?:number;why?:string}
/** `usual` is what an item usually takes. It is empty until enough work is finished. */
export type Spent={usual:Amount;heavy:Work[];works:Work[];most:number;mean?:number;count:number;waste?:{n:number;used:number;kinds:{name:string;n:number}[]};time:Paces}
/** `done` are the finished items, the newest first. Those from before anything was measured are left out. */
export function spentOf(done:{id:string;title:string;usage?:Usage}[],estimates:{[id:string]:Estimate},{works:loads,time,...usual}:Usual):Spent{
 const told=new Set<string>(),works:Work[]=[];let sum=0,count=0,noted=0;const each:Waste={read:0,check:0,retry:0,long:0}
 for(const{id,title,usage:u}of done){if(!u||told.has(id))continue
  const load=loads.find(l=>l.items.includes(id))
  const with1=u.used?(u.with??[]).filter(x=>x!==id):[];for(const x of[id,...with1])told.add(x)
  if(u.used){sum+=u.used;count+=with1.length+1}
  if(u.used&&u.waste){noted+=u.used;for(const k in each)each[k as keyof Waste]+=u.waste[k as keyof Waste]}
  const e=[id,...with1].map(x=>estimates[x]?.tokens??0),estimate=e.every(Boolean)?e.reduce((a,b)=>a+b,0):undefined
  works.push({id,title,load,time:time.works.find(t=>t.items.includes(id)),needed:u.needed,unknown:u.unknown,more:with1.length,used:u.used,reread:u.reread,waste:u.waste&&sumOf(u.waste),estimate,why:u.why??u.over?.why})}
 return{usual,time,heavy:works.filter(w=>w.load?.heavy).sort((a,b)=>b.load!.times!-a.load!.times!),works,most:Math.max(1,...works.flatMap(w=>[w.used??0,w.estimate??0])),mean:count?sum/count:undefined,count,waste:noted?{n:sumOf(each),used:noted,kinds:Object.entries(KINDS).map(([k,name])=>({name,n:each[k as keyof Waste]})).sort((a,b)=>b.n-a.n)}:undefined}
}
/** 「2.6倍」, or 「同じ」 where nobody would see a difference. */
export const timesOf=(n=0,usual=0)=>{const t=(n/usual).toFixed(1);return!n||!usual?'':t==='1.0'?'同じ':`${t}倍`}
/** The same behind a number, in brackets. */
export const besides=(times=0)=>timesOf(times,1)==='同じ'?'（いつもと同じ）':`（いつもの${times.toFixed(1)}倍）`
export const CAUSES={requests:'応答の回数',each:'1回あたりの量',checks:'GitHubでの検証'}
/** The tokens of an item. Where the conversations are not known it took even more. */
export const totalOf=(l:Load)=>amount(l.total!)+(l.part?'以上':'')
export const causeOf=(l:Load)=>[l.cause&&l.cause!=='checks'&&(l.causeTimes??0)>1&&`${CAUSES[l.cause]}がいつもの${l.causeTimes!.toFixed(1)}倍`,(l.also||l.cause==='checks')&&`${CAUSES.checks}が${amount(l.checks!)}`].filter(Boolean).join('、')
/** Seconds as the page says them. */
export const minutes=(s:number)=>{const m=Math.round(s/60);return m<1?'1分未満':m<60?`約${m}分`:`約${Math.floor(m/60)}時間${m%60?`${m%60}分`:''}`}
/** What a check ran for. The first run has no reason. */
export const WHYS={main:'mainの取り込み',fix:'修正の後',again:'同じコミットの再実行',local:'変更のない検査の繰り返し'}
export const spellOf=({why}:{why?:keyof typeof WHYS})=>why?`やり直し：${WHYS[why]}`:'1回目の検査'
/** The time of the checks of one work, in one line. */
export const pace=(t:Pace)=>[t.total>0&&`検査の時間は${minutes(t.total)}（${t.again?`うちやり直しは${minutes(t.again)}`:'やり直しはありません'}）`,t.untold&&'GitHubの検査は未計測'].filter(Boolean).join('。')
const paces=(t:Paces)=>t.works.length?{合計:t.total?minutes(t.total):'未計測',理由別:Object.fromEntries((t.by??[]).map(b=>[spellOf(b),minutes(b.took)])),'3件の作業で続いたやり直し':t.lasting&&minutes(t.lasting.again),いつもの2倍以上の検査:t.slow?.map(c=>`${c.name}：${minutes(c.took)}（いつもは${minutes(c.usual)}）`)}:undefined
const stages=(a:Amount)=>({使用量:a.total&&amount(a.total),GitHubでの検証の使用量:a.checks&&amount(a.checks),応答の回数:a.requests&&Math.round(a.requests),案の作成の回数:a.plan&&Math.round(a.plan),実装と検証の回数:a.build&&Math.round(a.build),受け入れの後の回数:a.after&&Math.round(a.after)})
export const told=(s:Spent)=>s.works.length?{平均:s.mean&&`1件あたり${amount(s.mean)}（${s.count}件の実績）`,いつもの量:s.usual.total||s.usual.requests?stages(s.usual):undefined,いつもの2倍以上の作業:s.heavy.length?s.heavy.map(({title,load,needed})=>({名前:title,倍率:`${load!.times}倍`,原因:causeOf(load!),...stages(load!),必要だった理由:needed})):undefined,無駄な使用量:s.waste&&{割合:part(s.waste.n,s.waste.used),種類:Object.fromEntries(s.waste.kinds.map(k=>[k.name,k.n?amount(k.n):'なし']))},検査の時間:paces(s.time),作業:s.works.map(w=>({検査:w.time&&pace(w.time),名前:w.title+(w.more?`ほか${w.more}件`:''),実績:w.used?amount(w.used):`未計測${w.unknown?`（${w.unknown}）`:''}`,無駄の割合:w.used&&w.waste!==undefined?part(w.waste,w.used):'未計測',同じ会話の読み直し:w.reread&&amount(w.reread),見込み:w.estimate&&amount(w.estimate),超過の理由:w.why}))}:undefined
