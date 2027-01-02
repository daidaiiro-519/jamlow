import {tick} from 'svelte'
import {go} from './go.svelte'
import {accept,refuse} from './act.svelte'
import {app} from './state.svelte'

export const lacks=()=>app.missed.map(c=>`条件${c.i+1}「${c.name}」を満たしていない。${app.notes[c.i]?.trim()?`\n要望：${app.notes[c.i]!.trim()}`:''}`).join('\n')
// The folded rows that the check opened: each is folded again when the check goes on.
let opened:HTMLDetailsElement[]=[]
const fold=()=>{for(const d of opened)d.open=false;opened=[]}
export async function mark(ok:boolean){const w=app.walk!;app.marks={...app.marks,[w.n]:ok};if(!ok&&!app.telling){app.telling=true;return}app.telling=false;if(w.n+1<app.v.stops(w.id).length)return step1(w.id,w.n+1)
  fold();app.walk={id:w.id,n:w.n+1}
  // Before the last press the item itself comes back, with what it changed inside the product.
  app.reading=false;if(app.structure&&app.runs[w.id]?.inside){go(w.id);await tick();document.querySelector('.inside')?.scrollIntoView({block:'start'})}}
// What opens over the home screen instead of being a screen of its own.
const over=(go?:string)=>go==='news'||go==='principles'
export async function step1(id:string,n:number){fold();if(!app.walk){app.marks={};app.notes={}}app.telling=false;app.walk={id,n};const c=app.v.stops(id)[n],own=app.v.list.find(i=>i.id===id)?.kind;if(c.of??own)app.kind=c.of??own!;go(over(c.go)?'':c.go!);app.news=c.go==='news';app.reading=c.go==='principles';await tick();
  // `tap` is what has to be opened first, such as a tile and then a part of its picture (`a >> b`); one that is open already stays open.
  for(const q of c.tap?.split(' >> ')??[]){const t=document.querySelector<HTMLElement>(q);if(t&&t.getAttribute('aria-expanded')!=='true'&&!(t.parentElement as HTMLDetailsElement|null)?.open){t.click();await tick()}}
  const seen=document.querySelector<HTMLElement>(c.on!);
  // What is folded on the item's screen is opened, so that the place the condition names can be seen.
  for(let d=seen?.parentElement?.closest('details');d;d=d.parentElement?.closest('details'))if(!d.open){d.open=true;opened.push(d)}
  if(seen&&getComputedStyle(seen).scrollMarginTop==='0px')seen.style.scrollMarginTop='66px'
  seen?.scrollIntoView({block:c.own||c.tap||seen.getBoundingClientRect().height>380?'start':'center'})
  // What the band would cover comes up, as far as the bar at the top.
  const low=(seen?.getBoundingClientRect().bottom??0)+12-(document.querySelector('.walk')?.getBoundingClientRect().top??innerHeight);if(c.own&&low>0)scrollBy(0,Math.min(low,Math.max(0,seen!.getBoundingClientRect().top-66)))}
export function stopWalk(){fold();const id=app.walk!.id;app.walk=null;app.reading=false;go(id)}
export async function verdict(ok:boolean,e:Event){app.open=app.walk!.id;app.news=app.reading=false;const end=()=>{app.walk=null;app.telling=false};if(ok)await accept(e,end);else{app.why=lacks();await refuse(e,end)}}
// Where the framed place can be seen: below the bar at the top or inside the list it scrolls in, and above the band.
const room=(e:Element)=>{let top=0,end=innerHeight,p=e.parentElement;if(e.closest('.walk'))return{top,end};for(;p&&p!==document.body;p=p.parentElement)if(/auto|scroll/.test(getComputedStyle(p).overflowY)){const b=p.getBoundingClientRect();top=Math.max(top,b.top);end=Math.min(end,b.bottom)}
 if(!top&&!e.closest('.bar'))top=document.querySelector('.bar')?.getBoundingClientRect().bottom??0;return{top:Math.max(0,top),end:Math.min(end,document.querySelector('.band.walk')?.getBoundingClientRect().top??end)}}
export function followCheck(){
 // Leaving the place a condition is checked at ends the check, so its band never covers another item. The operation itself may lead away (`to`).
 $effect(()=>{if(!app.walk)return;const all=app.v.stops(app.walk.id);if(!all.length){app.walk=null;return}const c=all[Math.min(app.walk.n,all.length-1)],home=over(c.go)?'':c.go;if(app.open!==home&&app.open!==c.to&&c.to!=='*'&&!(app.walk.n>=all.length&&app.open===app.walk.id))app.walk=null})
 $effect(()=>{if(!app.stop){app.frame=null;return}const c=app.stop;let id=0;const follow=()=>{const e=document.querySelector(c.on!),b=e?.getBoundingClientRect(),here=(c.go==='news'?app.news:c.go==='principles'?app.reading:!app.news&&!app.reading&&app.open===c.go)&&!app.talking&&!app.asking;const f=e&&b&&here?{x:b.x-5,y:b.y-5,w:b.width+10,h:b.height+10,...room(e)}:null;if(JSON.stringify(f)!==JSON.stringify(app.frame))app.frame=f;id=requestAnimationFrame(follow)};follow();return()=>cancelAnimationFrame(id)})
}
