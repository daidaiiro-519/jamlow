// Looks at the screens on the phone they are really shown on, in the 検証環境 only. Nothing is asked of the person: each screen they open is measured once it has settled.
import {commit} from './commit'
/** One thing that is wrong: a button or a text by its name, and what is the matter with it. */
import type {Bad,Screen as Seen,Device} from './format'
export type {Bad,Seen,Device}
/** The newest result of one kind of phone, kept in device/<name>. `load` is how long the page took to appear, `cost` the longest a check held it up, both in ms. */
/** The screen that is wrong on purpose. It shows that the check finds something, and does not count towards the result. */
export const PROBE='probe'
const ua=navigator.userAgent
export const phone=/iPhone/.test(ua)?'iPhone':/iPad/.test(ua)||/Macintosh/.test(ua)&&navigator.maxTouchPoints>1?'iPad':/Android/.test(ua)?'Android':''
const errors:string[]=[]
export function listen(){const add=(m:unknown)=>{if(errors.length<5)errors.push(String(m).slice(0,160))};addEventListener('error',e=>add(e.message));addEventListener('unhandledrejection',e=>add(e.reason?.message??e.reason))}
const SMALL=32 // px; a finger still finds a row of text this high, and nothing on the screens is meant to be lower
const nameOf=(e:Element)=>(e.getAttribute('aria-label')??(e as HTMLElement).innerText??'').trim().split('\n')[0].slice(0,24)||'名前のないボタン'
// The width the page is laid out in; `innerWidth` grows with what sticks out on a phone.
const wide=()=>document.documentElement.clientWidth
const past=(r:DOMRect)=>r.right>wide()+1?`右に${Math.round(r.right-wide())}px`:r.left<-1?`左に${Math.round(-r.left)}px`:''
// What lies in a part that scrolls sideways is reached by scrolling, not lost.
const slides=(e:Element|null):boolean=>{for(;e&&e.id!=='app';e=e.parentElement)if(/auto|scroll/.test(getComputedStyle(e).overflowX))return true;return false}
const floats=(e:Element|null):boolean=>{for(;e&&e.id!=='app';e=e.parentElement)if(/fixed|sticky/.test(getComputedStyle(e).position))return true;return false}
/** Everything on the screen that is cut off, hidden behind something, or too small to press. It only measures. */
export function inspect(root:Element=document.querySelector('#app')!):Bad[]{
 const bad:Bad[]=[], shown=(e:Element)=>{const r=e.getBoundingClientRect();return r.width>1&&r.height>1&&e.checkVisibility?.({opacityProperty:true,visibilityProperty:true})!==false?r:null}
 for(const e of root.querySelectorAll('button,a[href],summary,textarea')){
  const r=shown(e);if(!r)continue
  const name=nameOf(e), over=past(r)
  if(over){if(!slides(e))bad.push({kind:'button',name,why:`画面の${over}はみ出している`});continue}
  if(r.height<SMALL||r.width<SMALL){bad.push({kind:'button',name,why:`大きさが${Math.round(r.width)}×${Math.round(r.height)}pxで小さい`});continue}
  // A button behind a bar that stays in place comes out by scrolling; one that stays in place itself does not.
  const x=r.left+r.width/2,y=r.top+r.height/2;if(y<0||y>innerHeight||(e as HTMLButtonElement).disabled||e.closest('[inert]'))continue
  const top=document.elementFromPoint(x,y);if(top&&root.contains(top)&&!e.contains(top)&&!top.contains(e)&&(floats(e)||!floats(top))&&getComputedStyle(e).pointerEvents!=='none')bad.push({kind:'button',name,why:'ほかの表示に隠れている'})
 }
 const walk=document.createTreeWalker(root,NodeFilter.SHOW_TEXT),seen=new Set<Element>(),line=document.createRange()
 for(let n=walk.nextNode();n;n=walk.nextNode()){
  const e=n.parentElement;if(!e||!n.nodeValue?.trim()||seen.has(e)||e.closest('button,a,summary,textarea,svg,script,style'))continue;seen.add(e)
  if(!shown(e))continue
  line.selectNodeContents(n);const over=past(line.getBoundingClientRect());if(over&&!slides(e))bad.push({kind:'out',name:n.nodeValue.trim().slice(0,24),why:`画面の${over}はみ出している`})
 }
 for(const e of root.querySelectorAll('img')){const r=shown(e),over=r&&past(r);if(over&&!slides(e))bad.push({kind:'out',name:e.alt||'画像',why:`画面の${over}はみ出している`})}
 return bad.slice(0,8)
}
/** Shows on the phone itself that the check finds a button out of the screen and one behind something, with no press. Both are gone again before anything is drawn. */
export function tryOut():Bad[]{
 const root=document.createElement('div');root.style.cssText='position:fixed;inset:0;z-index:99'
 const put=(tag:string,text:string,left:string,top:number)=>{const e=document.createElement(tag);e.textContent=text;e.style.cssText=`position:absolute;left:${left};top:${top}px;width:150px;height:46px;white-space:nowrap`;root.append(e)}
 put('button','はみ出したボタン','calc(100% - 96px)',100);put('button','隠れたボタン','20px',200);put('div','','20px',200)
 document.querySelector('#app')!.append(root);try{return inspect(root)}finally{root.remove()}
}
/** Adds one screen to what was seen so far. A new version of the page starts over. */
export function add(old:Device|undefined,id:string,seen:Seen,cost:number,load:number):Device{
 const same=old?.commit===commit?old:undefined
 return{name:phone||'PC',size:`${wide()}×${innerHeight}`,commit,at:Date.now(),load:Math.round(load),cost:Math.max(same?.cost??0,cost),errors:[...new Set([...same?.errors??[],...errors])].slice(0,5),screens:{...same?.screens,[id]:seen}}
}
export const real=(d:Device)=>Object.entries(d.screens).filter(([id])=>id!==PROBE).map(([,s])=>s)
export const passes=(d:Device)=>!d.errors.length&&real(d).every(s=>!s.bad.length)
/** For Claude inside the page. */
export const describeDevice=(d:Device)=>({端末:`${d.name}（画面 ${d.size}）`,日時:new Date(d.at).toLocaleString('ja-JP'),結果:passes(d)?'合格':'不合格',検査した画面:real(d).map(s=>s.name),不合格の内容:real(d).flatMap(s=>s.bad.map(b=>`${s.name}：「${b.name}」が${b.why}`)),エラー:d.errors,表示時間:`${(d.load/1000).toFixed(1)}秒`,検査による待ち時間:`${d.cost}ミリ秒`,...(d.screens[PROBE]&&{検査用の画面の結果:d.screens[PROBE].bad.map(b=>`「${b.name}」が${b.why}`)})})
