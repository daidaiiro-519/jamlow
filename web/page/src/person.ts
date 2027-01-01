// The person in the session: the newest words of theirs that are shown there, and the picture they chose for themselves. Nothing of the picture leaves the page's own data (person/me): it is in no backup and no document.
import type {Entry,Status,Wish} from './send'
import {adoptedIn} from './plan'
import type {Work} from './session'
import {keep} from './operate'
/** What the words were: a wish, or what was done with an item. */
export type Words={id:string;at:number;what:'要望'|'採用'|'差し戻し'|'受け入れ';text:string}
export type Mood='stop'|'joy'|''
const RECENT=600000
/** The newest words of the person about a work that is not finished. Older ones are in the history. */
export function wordsOf({wishes,sent,entries,works}:{wishes:Wish[];sent:{[id:string]:Status};entries:Entry[];works:Work[]},now:number):Words|undefined{
 const on=new Set(works.map(w=>w.id)),l:Words[]=[]
 for(const w of wishes)if(!w.off&&(now-w.at<RECENT||on.has(w.id)||on.has(w.of??'')||entries.some(e=>on.has(e.id)&&e.from?.some(f=>f.wish===w.id))))l.push({id:w.of&&on.has(w.of)?w.of:w.id,at:w.at,what:'要望',text:w.said})
 for(const e of entries)for(const p of sent[e.id]?.log??[]){
  const text=p.said==='差し戻し'?p.reason??'':p.said==='受け入れ'?`「${e.title}」を受け入れ`:adoptedIn(p.said)?`「${sent[e.id].answer}」を採用`:''
  if(text&&(now-p.at<RECENT||on.has(e.id)))l.push({id:e.id,at:p.at,what:p.said==='差し戻し'||p.said==='受け入れ'?p.said:'採用',text})}
 return l.sort((a,b)=>b.at-a.at)[0]
}
/** Everything stops when an item is sent back, until its work goes on. An acceptance is shared by all for ten minutes. */
export const moodOf=(w:Words|undefined,works:Work[],now:number):Mood=>w?.what==='差し戻し'&&works.some(x=>x.id===w.id)&&!works.some(x=>x.id===w.id&&x.state==='play')?'stop':w?.what==='受け入れ'&&now-w.at<RECENT?'joy':''

export type Use='github'|'photo'|'drawing'
export type Me={name?:string;use:Use;github?:string;photo?:string;at:number}
/** What the person asked of Claude: the picture of their GitHub account, and why it could not be had. */
export type Asked={asked:number;why?:string}
export const nameOf=(me?:Me)=>me?.name||'あなた'
const picture=(s?:string)=>s?.startsWith('data:image/')?s:''
export const iconOf=(me?:Me)=>me&&me.use!=='drawing'?picture(me[me.use]):''
export const keepMe=(me:Me)=>keep([{op:'set',path:'person/me',data:me}])
export const askIcon=(a?:Asked)=>keep([a?{op:'set',path:'product/icon',data:a}:{op:'delete',path:'product/icon'}])

const load=(src:string)=>new Promise<HTMLImageElement>((ok,no)=>{const i=new Image();i.onload=()=>ok(i);i.onerror=()=>no(Error('not a picture'));i.src=src})
/** A square of this size from the middle of the picture, or all of it in the smallest form, which shows whether its corners are see-through. */
function square(i:HTMLImageElement,size:number){const c=document.createElement('canvas'),z=Math.min(i.naturalWidth,i.naturalHeight);c.width=c.height=size;c.getContext('2d',{willReadFrequently:true})!.drawImage(i,(i.naturalWidth-z)/2,(i.naturalHeight-z)/2,z,z,0,0,size,size);return c}
const open=(c:HTMLCanvasElement)=>{const s=c.width-1,g=c.getContext('2d')!;return[[0,0],[s,0]].some(([x,y])=>g.getImageData(x,y,1,1).data[3]<20)}
/** A figure on a see-through ground stands on the stage as it is; any other picture is cut round. */
export const clear=async(src:string)=>{try{return open(square(await load(src),48))}catch{return false}}
const LARGEST=120000
/** A chosen photo, small enough to be kept. Rejects what is no picture. */
export async function small(file:Blob):Promise<string>{
 const src=await new Promise<string>((ok,no)=>{const r=new FileReader();r.onload=()=>ok(r.result as string);r.onerror=()=>no(r.error);r.readAsDataURL(file)}),i=await load(src)
 if(!i.naturalWidth)throw Error('not a picture')
 for(const size of[240,180,120]){const c=square(i,size),s=open(c)?c.toDataURL('image/png'):c.toDataURL('image/jpeg',.85);if(s.length<=LARGEST)return s}
 return square(i,120).toDataURL('image/jpeg',.7)
}
