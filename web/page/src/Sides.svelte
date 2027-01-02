<script lang="ts">
 // How the changed place looks before and after, with a named frame around each part that changes. Both are only ever run in a frame without access to this page.
 import look from '../../../plugins/jamlow/skills/jamlow/assets/parts.html?raw'
 import type {Change} from './format'
 import {untrack} from 'svelte'
 let {c,names,says}:{c:Change;names:string[];says?:string[]}=$props()
 let frame=$state<HTMLIFrameElement>(), tall=$state(420), come=$state(false)
 const plain=(h:string)=>h.replace(/<script[\s\S]*?<\/script>/gi,'')
 const line=(i:number)=>{const badge=`<em>${i?'変更後':'変更前'}</em>`;return says?`<p>${badge}<span>${says[i].replace(/[&<]/g,c=>c==='&'?'&amp;':'&lt;')}</span></p>`:badge}
 const css=`<style>html,body{background:none!important}body{padding:0!important}.sides{display:grid;gap:12px}@media(min-width:600px){.sides{gap:8px;grid-template-columns:repeat(2,minmax(0,1fr))}}.side{position:relative;box-sizing:border-box;min-width:0;padding:10px 10px 14px;border-radius:16px;background:var(--tint)}.side.now{background:linear-gradient(var(--cream) 62%,var(--sand) 62% 86%,var(--hill) 86%)}.side.now.tall{padding-bottom:36px;background:linear-gradient(var(--cream) calc(100% - 26px),var(--sand) calc(100% - 26px) calc(100% - 11px),var(--hill) calc(100% - 11px))}.side.now.own,.side.now.tall.own{padding-bottom:14px;background:var(--cream)}.side>em,.side>p>em{display:inline-block;margin:0 0 5px;padding:2px 10px;border-radius:12px;background:var(--gray);color:var(--white);font:700 var(--size-note)/1.6 sans-serif}.side.now>em,.side.now>p>em{background:var(--notice)}.side>p{display:flex;gap:9px;margin:0 0 5px;font-size:var(--size-text);line-height:1.5;color:var(--ink)}.side>p em{flex:none;align-self:flex-start;margin:0}.side.now>p{font-weight:700}.held{position:relative;padding:18px 5px 5px;pointer-events:none}.held>:last-child{margin-bottom:0}.ring{position:absolute;box-sizing:border-box;border:3px solid var(--main);border-radius:12px}.held>b.name{position:absolute;box-sizing:border-box;max-width:100%;padding:2px 10px;border-radius:12px;background:var(--main);color:var(--white);box-shadow:0 0 0 2px var(--white);font:700 var(--size-note)/1.5 sans-serif}</style>`
 // The bands of the ground cross a tall picture in its middle: there they stand below it. A picture with a scene of its own gets no second ground, whatever its height.
 // The picture is laid out before the frames are drawn, and again whenever its size changes. A name stands on the upper edge of its frame; where another name is there already, it goes beside it, or to the lower edge.
 const run=`<script>let names=[],seen=new ResizeObserver(draw);const helds=[...document.querySelectorAll('.held')];
const add=(held,tag,name,css)=>{const e=document.createElement(tag);e.className=tag==='b'?'name':'ring';e.dataset.ring=name;Object.assign(e.style,css);held.append(e);return e};
function draw(){for(const held of helds){for(const e of held.querySelectorAll(':scope>.ring,:scope>b.name'))e.remove();const o=held.getBoundingClientRect(),put=[];for(const e of held.querySelectorAll('[data-scope]')){const name=e.dataset.scope,r=e.getBoundingClientRect();if(!names.includes(name)||!r.width||!r.height)continue;
const x=Math.max(0,r.left-o.left-4),y=Math.max(0,r.top-o.top-4),w=Math.min(o.width,r.right-o.left+4)-x,h=r.bottom-o.top+4-y;add(held,'div',name,{left:x+'px',top:y+'px',width:w+'px',height:h+'px'});
const b=add(held,'b',name,{});b.textContent=name;const bw=b.offsetWidth,bh=b.offsetHeight,over=(l,t)=>put.some(p=>l<p.l+p.w+3&&l+bw+3>p.l&&t<p.t+p.h&&t+bh>p.t),up=y-(h<48?bh-5:bh/2),low=y+h-bh/2;
let l=Math.max(0,Math.min(x+8,o.width-bw)),t=up;if(over(l,t)){const side=Math.max(...put.filter(p=>t<p.t+p.h&&t+bh>p.t).map(p=>p.l+p.w))+6;if(side+bw<=o.width)l=side;else t=low;while(over(l,t))t+=bh+2}b.style.left=l+'px';b.style.top=t+'px';put.push({l,t,w:bw,h:bh})}
held.style.minHeight=Math.max(0,...put.map(p=>p.t+p.h))+'px';const s=held.parentElement;s.classList.toggle('tall',held.offsetHeight>250);s.classList.toggle('own',!!held.querySelector('jam-scene'))}parent.postMessage({sides:document.documentElement.offsetHeight},'*')}
for(const s of document.querySelectorAll('.side'))seen.observe(s);addEventListener('message',e=>{if(e.source===parent&&Array.isArray(e.data?.names)){names=e.data.names;draw()}});addEventListener('load',draw)<\/script>`
 const page=untrack(()=>`${look}${css}<div class="sides"><section class="side was">${line(0)}<div class="held">${plain(c.was)}</div></section><section class="side now">${line(1)}<div class="held">${plain(c.now)}</div></section></div>${run}`)
 const send=()=>frame?.contentWindow?.postMessage({names:$state.snapshot(names)},'*')
 $effect(()=>{names;send()})
 const hear=(e:MessageEvent)=>{if(!frame||e.source!==frame.contentWindow||typeof e.data?.sides!=='number')return;tall=Math.min(2600,Math.max(120,Math.ceil(e.data.sides)));come=true}
</script>
<svelte:window onmessage={hear}/>
<iframe class:come bind:this={frame} onload={send} style:height={tall+'px'} title="変更前と変更後の比較" sandbox="allow-scripts" srcdoc={page}></iframe>
<style>iframe{display:block;width:100%;border:0;margin:0;opacity:0}.come{opacity:1}</style>
