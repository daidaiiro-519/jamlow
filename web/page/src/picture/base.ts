// What every part of a 完成イメージ shares: it draws itself into its own shadow root, so that the styles of the picture and those of the part never touch each other.
export const esc=(s:string|null|undefined)=>String(s??'').replace(/[&<>"]/g,c=>({'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;'})[c]!)
/** The screen of another product than Jamlow names its own colours (--own-main …): the parts inside it take them, without the hills. What stands around the screen stays as Jamlow draws it. */
const OWN=new CSSStyleSheet()
OWN.replaceSync(':host{--main:var(--own-main);--mascot:var(--own-main);--ink:var(--own-ink);--area:var(--own-ink);--wire:var(--own-ink);--cream:var(--own-soft);--mint:var(--own-soft);--mint-deep:var(--own-soft);--sand:var(--own-soft);--hill:var(--own-line);--outline:var(--own-line);--line:var(--own-line)}.land{display:none}')
/** A part is drawn again when an attribute or anything inside it changes, once for all changes made together. */
export abstract class Part extends HTMLElement{
 static observedAttributes=['name','at','work','size','head','still','press','sub']
 root=this.attachShadow({mode:'open'})
 private due=false
 connectedCallback(){new MutationObserver(()=>this.later()).observe(this,{childList:true,subtree:true,attributes:true,characterData:true});this.later()}
 attributeChangedCallback(){if(this.isConnected)this.later()}
 later(){if(this.due)return;this.due=true;const go=()=>{this.due=false;this.root.adoptedStyleSheets=getComputedStyle(this).getPropertyValue('--own-main')?[OWN]:[];this.draw()};document.readyState==='loading'?addEventListener('DOMContentLoaded',go,{once:true}):queueMicrotask(go)}
 abstract draw():void
 /** `<jam-part … />` is not closed for HTML, so what follows would stand inside it: such parts are put back beside each other. */
 protected loose(){for(let e;e=this.querySelector(':is(jam-part,jam-link,jam-step) :is(jam-part,jam-link,jam-step,jam-row,jam-area)');){let last=e.parentElement!.closest('jam-part,jam-link,jam-step')!;while(e){const next:Element|null=e.nextElementSibling;last.after(e);last=e;e=next}}}
}
/** The hills, for a picture `w` wide and `h` high. */
export const hills=(w:number,h:number)=>`<circle cx="${w*.88}" cy="26" r="11" fill="var(--sun)"/><path d="M0 ${h*.42}Q${w*.3} ${h*.36} ${w*.6} ${h*.41}T${w} ${h*.38}V${h}H0Z" fill="var(--sand)"/><path d="M0 ${h-34}Q${w*.28} ${h-52} ${w*.6} ${h-34}T${w} ${h-42}V${h}H0Z" fill="var(--hill)"/>`
export const land=(w:number,h:number)=>`<svg class="land" viewBox="0 0 ${w} ${h}" preserveAspectRatio="none" aria-hidden="true">${hills(w,h)}</svg>`
export const LAND='.land{position:absolute;inset:0;width:100%;height:100%}'
