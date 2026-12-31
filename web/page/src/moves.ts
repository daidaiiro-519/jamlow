import {css} from './dino'
import {css as six} from './band'
/** Movements are put on the page once, whichever picture comes first. */
const once=(id:string,text:string)=>{if(document.getElementById(id))return;const e=document.createElement('style');e.id=id;e.textContent=text;document.head.append(e)}
/** Those of the character. */
export const moving=()=>once('dino-css',css)
/** Those of the six of the session. */
export const playing=()=>once('band-css',six)
