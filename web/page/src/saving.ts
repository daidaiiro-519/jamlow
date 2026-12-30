// What a pressed button shows until what it does has been kept: it keeps its own colours and size, the record of the logo turns in it, and a check stands there once it is done.
import {fig} from './dino'
import {moving} from './moves'
const RECORD='<svg viewBox="0 0 30 30" aria-hidden="true"><g class="turn"><circle cx="15" cy="15" r="14" fill="var(--mascot-ink)"/><g fill="none" stroke="var(--hill)" stroke-width="1.6" stroke-linecap="round"><path d="M15 4.500A10.500 10.500 0 0 1 25.500 15M15 25.500A10.500 10.500 0 0 1 4.500 15"/></g><circle cx="15" cy="15" r="6" fill="var(--mascot-yellow)"/><circle cx="17.500" cy="12.500" r="1.500" fill="var(--mascot-orange)"/><circle cx="15" cy="15" r="1.500" fill="var(--white)"/></g></svg>'
const CHECK='<svg viewBox="0 0 30 30" aria-hidden="true"><circle cx="15" cy="15" r="14" fill="var(--mascot-yellow)"/><path d="M8.500 15.500l4.500 4.500 8.500-10" fill="none" stroke="var(--mascot-ink)" stroke-width="3" stroke-linecap="round" stroke-linejoin="round"/></svg>'
/** How long 保存しました stays before the next screen. */
const SEEN=900
export type Saving={done:()=>Promise<void>;end:()=>void}
export function saving(el:Element|null|undefined):Saving{
 if(!el)return{done:async()=>{},end:()=>{}}
 moving()
 const o=document.createElement('span'),width=el.getBoundingClientRect().width,wide=width>=130,roomy=width>=200,stands=roomy&&el.matches('.sheet .go')
 // The colour stays the one the button had when it was pressed. Its own words are hidden by design.css.
 o.className=roomy?'saving':'saving tight';o.style.color=getComputedStyle(el).color
 const show=(picture:string,words:string,who:number,notes='')=>o.innerHTML=picture+`<span class="words${wide?'':' unseen'}">${words}</span>`+(roomy?notes:'')+(stands?`<span class="who" aria-hidden="true">${fig(who,who===1?0:1)}</span>`:'')
 show(RECORD,'保存中',1,'<i aria-hidden="true">♪</i><i aria-hidden="true">♫</i>')
 el.append(o);el.setAttribute('data-saving','');el.setAttribute('aria-busy','true')
 return{
  async done(){show(CHECK,'保存しました',4);el.setAttribute('data-saving','done');await new Promise(r=>setTimeout(r,SEEN))},
  end(){o.remove();el.removeAttribute('data-saving');el.removeAttribute('aria-busy')}}
}
