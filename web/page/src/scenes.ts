// 今のプロダクト: what a person can do with the product today, by the scene of use (`product/scenes`). Every accepted item of the product adds one thing;
// its words and its steps are those of its result (runs/<ID>.inside.diff.now), so nothing about it is written twice.
import type {Scenes,Shown,Place,Inside} from './format'
export type {Scenes,Shown,Place}
export type View='mobile'|'pc'
/** `screen` is what the step shows. One that names none leaves the screen of the step before it. */
export type Step={name:string;sub:string;screen?:string}
export type Able={id:string;says:string;art:number;at:number;steps:Step[]}
export type Scene={name:string;art:number;list:Able[]}
type Done={id:string;title:string;art:number;at:number}
/** The scenes that hold something, each with the newest first, in the order of use. An item stands in the first scene that names it. */
export function scenesOf(s:Scenes|undefined,done:Done[],runs:{[id:string]:{inside?:Inside}}):Scene[]{
 const seen=new Set<string>()
 return(s?.list??[]).map(({name,art,items})=>({name,art,list:items.flatMap(id=>{const i=done.find(d=>d.id===id);if(!i||seen.has(id))return[];seen.add(id);const now=runs[id]?.inside?.diff?.now
  return[{id,says:now?.says||i.title,art:i.art,at:i.at,steps:steps(now?.flow??[])}]}).sort((a,b)=>b.at-a.at)})).filter(s=>s.list.length)
}
const steps=(flow:{name:string;sub?:string;screen?:string}[][]):Step[]=>{let last:string|undefined
 const l=flow.filter(c=>c.length).map(c=>({name:c.map(s=>s.name).join('と'),sub:c.map(s=>s.sub).filter(Boolean).join('、'),screen:last=c.find(s=>s.screen)?.screen??last})),first=l.find(s=>s.screen)?.screen
 return l.map(s=>({...s,screen:s.screen??first}))}
/** The newest of everything. */
export const newestOf=(l:Scene[])=>l.flatMap(s=>s.list).reduce<Able|undefined>((a,b)=>a&&a.at>=b.at?a:b,undefined)
/** The picture of a screen as it is now: the one of the item accepted last, whenever it was taken. `old` are those no longer needed. The one just before stays, so that there is a picture where the newest acceptance is taken back, and one that waits to be accepted stays too. */
export function currentOf(all:{[item:string]:Shown},accepted:(item:string)=>number|undefined){
 const l=Object.keys(all).flatMap(id=>{const at=accepted(id);return at===undefined?[]:[{id,at}]}).sort((a,b)=>b.at-a.at)
 return{now:l.length?all[l[0].id]:undefined,old:l.slice(2).map(a=>a.id)}
}
export const viewName=(v:string)=>v==='pc'?'PC':'モバイル'
/** Where on the screen a wish points, in words. */
export const placeName=(p:Place,title:string)=>`「${title}」の「${p.step}」の画面（${viewName(p.view)}）`
// The way through the scenes: rows of at most three, the next row led back the other way, as the road goes.
export type Spot={x:number;y:number;side:1|-1}
const ROW=118
export function spotsOf(n:number):{spots:Spot[];height:number;road:string}{
 const rows=Math.max(1,Math.ceil(n/3)),each=Array.from({length:rows},(_,r)=>Math.floor(n/rows)+(r<n%rows?1:0))
 const spots=each.flatMap((k,r)=>{const xs=k===1?[50]:k===2?[30,70]:[17,50,83];if(r%2)xs.reverse();return xs.map(x=>({x,y:16+r*ROW+(k===3&&x===50?0:16),side:(x>50?-1:1) as 1|-1,r}))})
 const at=(s:Spot)=>[s.x*3.6,s.y+34],road=spots.map((s,i)=>{const[x,y]=at(s);if(!i)return`M${x} ${y}`;const b=spots[i-1],[u,v]=at(b);if(b.r===s.r)return`Q${(x+u)/2} ${Math.min(y,v)-6} ${x} ${y}`;const out=b.r%2?Math.max(6,Math.min(x,u)-58):Math.min(354,Math.max(x,u)+58);return`C${out} ${v+18} ${out} ${y-18} ${x} ${y}`}).join('')
 return{spots,height:rows*ROW+20,road}
}
