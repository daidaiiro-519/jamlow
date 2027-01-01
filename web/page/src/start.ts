// How the page starts. index.html already holds the loading screen (made by vite.config.mjs when the page is built), so it stands before any script has arrived.
// The page is put together behind it and shown once, when everything its first screen needs has come.
import {ready} from './rules'
import {begin,canSend} from './send'
let kept:HTMLElement|null=null
const screen=()=>document.getElementById('start')
const within=<T>(p:Promise<T>,ms:number)=>Promise.race([p,new Promise<void>(ok=>setTimeout(ok,ms))])
/** Only the 検証環境 has place.json beside it, which names the 正式版. */
export const place:Promise<string>=fetch('place.json').then(async r=>{const u=r.ok?(await r.json()).formal:'';return /^https:\/\//.test(u)?u:''}).catch(()=>'')
const say=(text:string)=>{const s=screen();if(!s)return;s.querySelector('p')!.textContent=text;(s.querySelector('button') as HTMLElement).hidden=false}
/** Everything that is asked for before the page is built. */
export async function arrive():Promise<boolean>{
 const names=['answers','items','plans','wishes','runs','goals','order','mixes','product','talk','doing','remarks','events'].map(n=>begin(n).first)
 screen()?.querySelector('button')?.addEventListener('click',()=>location.reload())
 const slow=setTimeout(()=>say('読み込みに時間がかかっています'),20000)
 const all=await Promise.all([Promise.all(names),ready.then(()=>true),within(Promise.allSettled([canSend(),place]),8000)]).catch(()=>null)
 clearTimeout(slow)
 if(!all||all[0].includes(false)){say('読み込めませんでした');return false}
 return true
}
// Where the person was, kept in this browser only, so that a page that is loaded again opens at the same item and place.
type Spot={open:string;kind:string;y:number;at:number}
const KEY='jamlow.spot',HERE='jamlow.here',LONG=30*60000
export function keepSpot(open:string,kind:string){try{localStorage.setItem(KEY,JSON.stringify({open,kind,y:Math.round(scrollY),at:Date.now()}))}catch{}}
/** A backlog is only kept while the page is loaded again in the same window: opened anew, the page begins with the session. */
export function lastSpot():Spot|null{try{const again=sessionStorage.getItem(HERE);sessionStorage.setItem(HERE,'1');const s=JSON.parse(localStorage.getItem(KEY)??'null');return s&&typeof s.open==='string'&&Date.now()-s.at<LONG&&(s.open||again)?s:null}catch{return null}}
/** When the page appeared, in ms after it was opened. */
export const shown={at:0}
/** Takes the loading screen away, once the page behind it has stopped changing its height and stands where the person was. */
export async function lift(y=0){
 let tall=-1,same=0
 for(let n=0;n<25&&same<2;n++){await new Promise(r=>setTimeout(r,50));const t=document.documentElement.scrollHeight;same=t===tall?same+1:0;tall=t}
 if(y)scrollTo(0,y)
 const s=screen();if(!s)return
 shown.at=performance.now();s.classList.add('gone');kept=s;setTimeout(()=>{if(s.classList.contains('gone'))s.remove()},300)
}
/** Showing the page has failed: the loading screen comes back with the reason and its button. The page opens at the home next time, since the place it was at may be what failed. */
export function stuck(e:unknown){
 console.error(e);try{localStorage.removeItem(KEY)}catch{}
 const s=screen()??kept;if(!s)return
 s.classList.remove('gone');document.body.append(s);say('画面を表示できませんでした')
}
/** Keeps what is being looked at in its place while something above it changes. Returns what to do once the page has changed. */
export function anchor():()=>void{
 if(scrollY<=0)return()=>{}
 const seen=[...document.querySelectorAll<HTMLElement>('#app :is(h1,h2,h3,p,li,button,section,details,summary,figure,.lead)')].map(e=>({e,y:e.getBoundingClientRect().top})).filter(({e,y})=>y>=0&&y<innerHeight&&!e.closest('.say,.band,.news,.sheet,.talk')).sort((a,b)=>a.y-b.y)
 // A row stands for what is being read, so a row that comes in under the heading above it does not push it down.
 return()=>{const there=seen.filter(({e})=>e.isConnected),k=there.find(({e})=>e.dataset.id)??there[0];if(!k)return;const by=k.e.getBoundingClientRect().top-k.y;if(Math.abs(by)>=1)scrollBy({top:by,behavior:'instant'})}
}
