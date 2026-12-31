// The pictures of the product's screens (`screens/<item>-<screen>`). They are large, so those of a screen are read when it is first looked at.
import {untrack} from 'svelte'
import {app} from './state.svelte'
import {currentOf,placeName,type Place,type Shown} from './scenes'
import {among,drop} from './send'
import {ask} from './operate'
const asked=new Set<string>()
/** Each opening looks again, since an acceptance may have brought newer ones. What is there already stays in sight meanwhile. */
export const lookAgain=()=>{asked.clear();app.unread=[]}
const acceptedAt=(id:string)=>{const i=app.v.item(id);return i?.stage==='done'?i.at:undefined}
/** The screen as it is now: null where there is no picture, undefined while it is being read, 'unread' where it could not be. */
export function screenAt(name:string):Shown|null|undefined|'unread'{
 const all=app.screens[name];untrack(()=>read(name));if(!all)return app.unread.includes(name)?'unread':undefined
 return currentOf(all,acceptedAt).now??null
}
async function read(name:string){
 if(asked.has(name))return;asked.add(name)
 let all:{[id:string]:Shown}|undefined
 for(const wait of[0,1500,3000]){if(wait)await new Promise(r=>setTimeout(r,wait));all=await among<Shown>('screens','screen',name);if(all)break}
 if(!all){app.unread=[...app.unread,name];return}
 const of=Object.fromEntries(Object.entries(all).map(([id,d])=>[id.slice(0,-name.length-1),d]));app.screens={...app.screens,[name]:of}
 // Old screens are not kept: what two later acceptances replaced goes.
 for(const id of currentOf(of,acceptedAt).old)await drop(`screens/${id}-${name}`)
}
/** A wish about the part of a screen that was pressed. `bad` is why it could not be sent, `note` what is missing though it was. */
/** Sends a wish about a place on a screen. One that was kept and not told to Claude stands with the others that wait to be sent again. */
export async function wish(said:string,place:Place,says:string,el:Element){
 const text=`${placeName(place,says)}の、左から${place.x}%、上から${place.y}%の部分への要望を、アイテムに整理してください：${said}`,r=await ask(text,{said,at:Date.now(),of:'product',place},el)
 if(r.unsent)app.unsent={why:r.unsent,texts:[...app.unsent?.texts??[],text]}
 return r
}
