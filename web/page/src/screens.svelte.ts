// The pictures of the product's screens (`screens/<name>`). They are large, so each is read when it is first looked at.
import {untrack} from 'svelte'
import {app} from './state.svelte'
import {currentOf,placeName,type Place,type Shown} from './scenes'
import {ask,replace,stored} from './send'
const asked=new Set<string>()
/** Each opening looks again, since an acceptance may have brought newer ones. What is there already stays in sight meanwhile. */
export const lookAgain=()=>asked.clear()
/** The screen as it is now: null where there is no picture, undefined while it is being read. */
export function screenAt(name:string):Shown|null|undefined{
 const all=app.screens[name];untrack(()=>read(name));if(!all)return undefined
 return currentOf(all,id=>app.v.item(id)?.stage==='done').now??null
}
async function read(name:string){
 if(asked.has(name))return;asked.add(name)
 const all=await stored<{[id:string]:Shown}>('screens/'+name)??{};app.screens={...app.screens,[name]:all}
 // Only the screens of today are kept: what a newer accepted picture replaced goes.
 const {kept}=currentOf(all,id=>app.v.item(id)?.stage==='done');if(Object.keys(kept).length<Object.keys(all).length)replace('screens/'+name,kept)
}
/** A wish about the part of a screen that was pressed. Why it could not be sent, or nothing. */
export const wish=(said:string,place:Place,says:string,el:Element)=>ask(`${placeName(place,says)}の、左から${place.x}%、上から${place.y}%の部分への要望を、アイテムに整理してください：${said}`,{said,at:Date.now(),of:'product',place},el)
