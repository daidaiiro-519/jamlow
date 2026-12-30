// The place, who stands there, and the device whose screen is shown.
import {css as moves,fig} from '../dino'
import {people} from '../people'
import {LAND,Part,esc,land} from './base'
import {work} from './art'
/** <jam-scene>: the hills behind what it holds. `row` puts its contents side by side, standing on the ground. */
export class Scene extends Part{draw(){const n=this.hasAttribute('row');if(!this.root.firstChild)new ResizeObserver(()=>this.paint()).observe(this)
 this.root.innerHTML=`<style>:host{display:block;position:relative;border-radius:16px;overflow:hidden;background:var(--cream);margin:0 0 12px}${LAND}.in{position:relative;padding:16px 14px ${n?14:40}px}.row{display:flex;align-items:flex-end;justify-content:space-around;gap:8px}::slotted(*){min-width:0}</style><span class="back"></span><div class="in${n?' row':''}"><slot></slot></div>`;this.paint()}
 paint(){const b=this.root.querySelector('.back');if(b&&this.clientWidth)b.innerHTML=land(this.clientWidth,this.clientHeight)}}
/** <jam-dino work="talk|build|check|show|done">: the mascot. `size` is its width, `still` stops it, `head` shows the head alone. */
export class Mascot extends Part{draw(){const h=this.hasAttribute('head'),w=Number(this.getAttribute('size'))||(h?36:84)
 this.root.innerHTML=`<style>:host{display:block;flex:none;width:${w}px}${moves}</style><span class="${h||this.hasAttribute('still')?'still':''}">${h?fig(3,0).replace(/viewBox="[^"]*"/,'viewBox="17 -2 98 82"'):fig(work(this.getAttribute('work')))}</span>`}}
/** <jam-person name="受付"> and <jam-claude name="Claude">: who acts, with the name below. */
class Someone extends Part{who=0;draw(){const n=this.getAttribute('name'),w=Number(this.getAttribute('size'))||58
 this.root.innerHTML=`<style>:host{display:block;flex:none;width:min-content;min-width:${w}px;text-align:center}svg{display:block;width:${w}px;margin:auto}b{display:inline-block;margin-top:3px;padding:1px 9px;border-radius:10px;background:var(--white);color:var(--ink);font-size:var(--size-small);line-height:1.5;white-space:nowrap}</style><svg viewBox="-24 -47 48 48" aria-hidden="true">${people[this.who]}</svg>${n?`<b>${esc(n)}</b>`:''}`}}
export class Person extends Someone{who=0}
export class Claude extends Someone{who=1}
/** <jam-phone name="予約"> and <jam-window name="管理画面">: the frame of a phone, and of a window on a computer. What they hold is the screen. */
export class Phone extends Part{draw(){const n=this.getAttribute('name')
 this.root.innerHTML=`<style>:host{display:block;box-sizing:border-box;width:100%;max-width:${Number(this.getAttribute('size'))||264}px;margin:0 auto;border:6px solid var(--own-ink,var(--area));border-radius:30px;background:var(--own-paper,var(--white));color:var(--own-ink,var(--ink));overflow:hidden}i{display:block;width:62px;height:5px;margin:8px auto 0;border-radius:3px;background:var(--off)}b{display:block;padding:8px 14px 0;text-align:center;font-size:var(--size-head);color:var(--own-ink,var(--ink));overflow-wrap:anywhere}div{padding:12px 13px 16px}::slotted(.card){border:1px solid var(--line)}</style><i></i>${n?`<b>${esc(n)}</b>`:''}<div><slot></slot></div>`}}
export class Window extends Part{draw(){
 this.root.innerHTML=`<style>:host{display:block;box-sizing:border-box;width:100%;border:4px solid var(--own-ink,var(--area));border-radius:16px;background:var(--own-paper,var(--white));color:var(--own-ink,var(--ink));overflow:hidden}p{display:flex;align-items:center;gap:6px;margin:0;padding:7px 12px;background:var(--own-ink,var(--area));color:var(--white);font-size:var(--size-small);font-weight:700;line-height:1.4}i{flex:none;width:9px;height:9px;border-radius:50%;background:var(--hill)}i+i{background:var(--gold)}i+i+i{background:var(--mascot-orange)}span{margin-left:6px;min-width:0;overflow-wrap:anywhere}div{padding:13px}::slotted(.card){border:1px solid var(--line)}</style><p><i></i><i></i><i></i><span>${esc(this.getAttribute('name'))}</span></p><div><slot></slot></div>`}}
