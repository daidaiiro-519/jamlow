// The person in the session: their name and the picture they chose for themselves. Nothing of the picture leaves the page's own data (person/me): it is in no backup and no document.
import {keep} from './operate'
export type Use='github'|'photo'|'drawing'
export type Me={name?:string;use:Use;github?:string;photo?:string;at:number}
/** What the person asked of Claude: the picture of their GitHub account, and why it could not be had. */
export type Asked={asked:number;why?:string}
export const nameOf=(me?:Me)=>me?.name||'あなた'
const picture=(s?:string)=>s&&/^data:image\/(png|jpeg|webp|gif);base64,/.test(s)?s:''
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
