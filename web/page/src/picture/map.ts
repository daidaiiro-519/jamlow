// <jam-map><jam-row><jam-part id="you" name="利用者" art="person"></jam-part></jam-row><jam-area name="サービス"><jam-row>…</jam-row></jam-area><jam-link from="you" to="api"></jam-link></jam-map>
// What something is made of and how its parts work together. Only the parts and their links are written: this finds the places and the ways of the lines.
import {css as moves} from '../dino'
import {LAND,Part,esc,land} from './base'
import {art} from './art'
import {gap,plan,route,SLOT,type Box,type Link,type Plan} from './route'
type Row={parts:Element[];area:number}
export class MapPart extends Part{
 now=''
 private rows:Row[]=[];private parts:Element[]=[];private links:Link[]=[];private both:boolean[]=[];private p!:Plan
 draw(){this.loose();if(!this.root.firstChild)new ResizeObserver(()=>this.paint()).observe(this)
  const rows:Row[]=[],areas:string[]=[],take=(e:Element,area:number)=>{const l=[...e.querySelectorAll(':scope>jam-part')];for(let i=0;i<l.length;i+=3)rows.push({parts:l.slice(i,i+3),area})}
  const each=(list:Iterable<Element>,area:number)=>{for(const e of list){if(e.localName==='jam-row')take(e,area);else if(e.localName==='jam-part')rows.push({parts:[e],area});else if(e.localName==='jam-area'){areas.push(e.getAttribute('name')??'');each(e.children,areas.length-1)}}}
  each(this.children,-1);this.rows=rows;this.parts=rows.flatMap(r=>r.parts)
  const ids=this.parts.map(e=>e.id),marked=[...this.querySelectorAll('jam-link')].map(e=>({from:ids.indexOf(e.getAttribute('from')??''),to:ids.indexOf(e.getAttribute('to')??''),both:e.hasAttribute('both')}))
  for(const[i,l]of marked.entries())if(l.from<0||l.to<0||l.from===l.to)console.error(`jam-link ${i+1}: from と to には、図にある jam-part の id を書く`)
  const good=marked.filter(l=>l.from>=0&&l.to>=0&&l.from!==l.to);this.links=good;this.both=good.map(l=>l.both)
  this.p=plan(rows.flatMap((r,row)=>r.parts.map((_,col)=>({row,col,of:r.parts.length,area:r.area}))),rows.length,this.links)
  if(!ids.includes(this.now))this.now=''
  const part=(e:Element)=>{const more=!!e.innerHTML.trim(),t=more?'button':'div',on=this.now===e.id&&more;return`<${t} class="part${e.getAttribute('art')==='person'?' person':''}${['new','off','dim'].filter(k=>e.hasAttribute(k)).map(k=>' '+k).join('')}" data-id="${esc(e.id)}" ${more?`type="button" aria-expanded="${on}"`:''}>${art(e.getAttribute('art'))}<span><b>${esc(e.getAttribute('name'))}</b>${e.getAttribute('sub')?`<small>${esc(e.getAttribute('sub'))}</small>`:''}</span></${t}>`}
  // Each strip between two rows is as high as its lines need; a frame begins and ends inside the strip.
  const side=(area:number,s:number,min:number)=>{const n=this.p.sides.get(area)?.[s]??0;return min+(n?n*SLOT+(area<0?8:4):0)}
  let html='',was=-1;rows.forEach((r,i)=>{const h=gap(this.p.lanes[i]);if(r.area!==was){if(was>=0)html+='<div class="foot"></div></section>';html+=`<div class="gap" style="height:${i||this.p.lanes[0]?h:2}px"></div>`;if(r.area>=0)html+=`<section data-area="${r.area}" style="padding:0 ${side(r.area,1,9)}px 0 ${side(r.area,0,9)}px"><h6>${esc(areas[r.area])}</h6>`}else html+=`<div class="gap" style="height:${i?h:2}px"></div>`;was=r.area
   const long=(e:Element)=>!!e.getAttribute('art')&&((e.getAttribute('name')??'').length>7||(e.getAttribute('sub')??'').length>6)
   html+=`<div class="row${r.parts.length>2?' slim':r.parts.length>1&&r.parts.some(long)?' tall':''}">${r.parts.map(part).join('')}</div>`});if(was>=0)html+='<div class="foot"></div></section>'
  if(this.p.lanes[rows.length])html+=`<div class="gap" style="height:${gap(this.p.lanes[rows.length])}px"></div>`
  const d=this.parts.find(e=>e.id===this.now)
  this.root.innerHTML=`<style>:host{display:block;margin:0 0 12px}.map{position:relative;border-radius:16px;overflow:hidden;background:var(--cream)}${LAND}.lines{position:absolute;inset:0;width:100%;height:100%;pointer-events:none}.in{position:relative;padding:14px ${side(-1,1,12)}px 44px ${side(-1,0,12)}px}
section{margin:0 -4px;border-radius:20px;background:var(--mint);box-shadow:inset 0 0 0 4px var(--area)}h6{margin:0;padding:9px 6px 5px;font-size:var(--size-small);line-height:1.3;color:var(--ink)}h6.r{text-align:right}h6.c{text-align:center}section>.gap:first-of-type{height:4px}.foot{height:13px}
.row{display:flex;justify-content:center;gap:28px}.slim{gap:20px}.part{flex:1 1 0;min-width:0;max-width:176px;box-sizing:border-box;display:flex;align-items:center;justify-content:center;gap:5px;padding:7px 4px;min-height:54px;border:3px solid var(--mascot);border-radius:15px;background:var(--white);color:var(--ink);font:inherit;line-height:1.3;text-align:center}.slim .part,.tall .part{flex-direction:column;gap:2px;padding:6px 2px}.art{flex:none;width:32px;height:32px}
.part span{min-width:0}.part b{display:block;font-size:var(--size-small);word-break:auto-phrase;overflow-wrap:anywhere}.part small{display:block;font-size:var(--size-note);color:var(--sub);word-break:auto-phrase;overflow-wrap:anywhere}
.person{border-color:var(--person);border-radius:30px}.new{border-color:var(--notice);background:var(--peach)}.off{border:2.5px dashed var(--notice);background:var(--blank)}.dim{border-color:var(--off);background:var(--blank);color:var(--sub)}.dim .art{opacity:.5}button{cursor:pointer}button[aria-expanded=true]{border-color:var(--main);background:var(--mint-deep);box-shadow:0 0 0 1px var(--main)}button:focus-visible{outline:2px solid var(--focus);outline-offset:2px}
.more{margin:8px 0 0;padding:11px 14px;border-radius:14px;background:var(--white);border:1px solid var(--line);font-size:var(--size-text);line-height:1.55;color:var(--ink)}.more>b{display:block;font-size:var(--size-body);color:var(--main)}${moves}</style><div class="map"><span class="back"></span><div class="in">${html}</div><svg class="lines" aria-hidden="true"></svg></div>${d?`<div class="more"><b>${esc(d.getAttribute('name'))}</b>${d.innerHTML}</div>`:''}`
  for(const b of this.root.querySelectorAll<HTMLElement>('button'))b.onclick=()=>{const id=b.dataset.id!;this.now=this.now===id?'':id;this.draw();this.root.querySelector<HTMLElement>(`[data-id="${CSS.escape(id)}"]`)?.focus()}
  this.paint()}
 /** The lines are drawn on what the browser really laid out, so that they always meet their parts, also where the page enlarges the picture (zoom). */
 paint(){const map=this.root.querySelector<HTMLElement>('.map');if(!map?.clientWidth||!this.p)return
  const o=map.getBoundingClientRect(),W=map.clientWidth,H=map.clientHeight,z=o.width/map.offsetWidth,rect=(e:Element)=>{const r=e.getBoundingClientRect();return{x:(r.left-o.left)/z,y:(r.top-o.top)/z,w:r.width/z,h:r.height/z}}
  this.root.querySelector('.back')!.innerHTML=land(W,H)
  let n=0;const cards=[...this.root.querySelectorAll('.part')],b:Box[]=this.rows.flatMap((r,row)=>r.parts.map((_,col)=>({...rect(cards[n++]),row,col,area:r.area})))
  const at=[...this.root.querySelectorAll('.row')].map(rect),strips=Array.from({length:at.length+1},(_,i):[number,number]=>[i?at[i-1].y+at[i-1].h:at[0].y-gap(this.p.lanes[0]),i<at.length?at[i].y:at[i-1].y+at[i-1].h+gap(this.p.lanes[i])])
  // Between a row outside a frame and one inside it, the lines turn outside the frame, before its name.
  const areas=[...this.root.querySelectorAll('section')].map(rect);for(const s of strips)for(const a of areas){if(a.y>s[0]&&a.y<s[1])s[1]=a.y;const low=a.y+a.h;if(low>s[0]&&low<s[1])s[0]=low}
  const ways=route(this.p,b,this.links,strips,new Map([[-1,[0,W] as [number,number]],...[...this.root.querySelectorAll<HTMLElement>('section')].map((e,i)=>[Number(e.dataset.area),[areas[i].x+3,areas[i].x+areas[i].w-3]] as [number,[number,number]])])),off=this.parts.map(e=>e.hasAttribute('off')),now=this.parts.findIndex(e=>e.id===this.now)
  const cut=(l:number[][],i:number)=>{const[x,y]=l[i],[p,q]=l[i?i-1:1],d=Math.hypot(p-x,q-y);return[x+(p-x)*5/d,y+(q-y)*5/d]}
  this.root.querySelector('.lines')!.innerHTML=`<defs>${[['g','var(--wire)'],['o','var(--main)']].map(([i,c])=>`<marker id="${i}" viewBox="0 0 8 8" refX="4" refY="4" markerWidth="10" markerHeight="10" markerUnits="userSpaceOnUse" orient="auto-start-reverse"><path d="M0 0L8 4L0 8Z" fill="${c}"/></marker>`).join('')}</defs>`+ways.map((l,i)=>{const{from,to}=this.links[i],no=off[from]||off[to],on=!no&&now>=0&&(from===now||to===now),tip=no?'':`url(#${on?'o':'g'})`,p=l.map((q,j)=>!no&&(j===l.length-1||!j&&this.both[i])?cut(l,j):q)
   return`<path data-link="${i}" data-way="${l.map(q=>q.map(v=>Math.round(v*10)/10).join(' ')).join('L')}" d="M${p.map(q=>q.join(' ')).join('L')}" fill="none" stroke="${no?'var(--notice)':on?'var(--main)':'var(--wire)'}" stroke-width="${on?3.5:2}" stroke-linejoin="round" ${no?'stroke-dasharray="4 5"':`marker-end="${tip}" ${this.both[i]?`marker-start="${tip}"`:''}`}/>`}).join('')
  // The name of a frame stands where no line comes in.
  for(const h of this.root.querySelectorAll<HTMLElement>('h6')){const r=rect(h),w=h.textContent!.length*13.5+14,down=ways.flatMap(l=>l.slice(1).flatMap((q,i)=>Math.abs(q[0]-l[i][0])<1&&Math.min(q[1],l[i][1])<r.y+r.h&&Math.max(q[1],l[i][1])>r.y?[q[0]]:[])),free=([a,z]:number[])=>down.filter(x=>x>a-6&&x<z+6).length
   const spots:[string,number[]][]=[['c',[r.x+r.w/2-w/2,r.x+r.w/2+w/2]],['',[r.x,r.x+w]],['r',[r.x+r.w-w,r.x+r.w]]];h.className=spots.reduce((q,s)=>free(s[1])<free(q[1])?s:q)[0]}}
}
