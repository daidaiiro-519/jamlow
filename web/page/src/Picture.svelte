<script lang="ts">
 // The 完成イメージ of an item whose plans are kept in the database (`plans/<id>`), so an item can be added without changing this page.
 // A plan brings `picture` (HTML that can be operated). It is only ever run in a frame without access to this page, its data or its login.
 import Frame from './Frame.svelte'
 import Dino from './Dino.svelte'
 import {anchor} from './start'
 import {app} from './state.svelte'
 import look from '../../../plugins/jamlow/skills/jamlow/assets/parts.html?raw'
 import {tick,untrack} from 'svelte'
 import type {Words} from './words'
 const BIG=1.3
 let {w,seeing,start='',current='',pick=''}:{w:Words;pick?:string;current?:string;start?:string;seeing?:(name:string)=>void}=$props()
 let at=$state(untrack(()=>Math.max(0,w.answers.findIndex(a=>a.name===start)))), here=$state(''), frame=$state<HTMLIFrameElement>()
 let a=$derived(w.answers[at])
 // With one plan there is nothing to choose between: neither a recommendation nor a comparison.
 // The bands of the ground cross a tall picture in its middle: there they stand below it. A picture with a scene of its own gets no second ground, whatever its height.
 const TALL=300
 const several=$derived(w.answers.length>1)
 $effect(()=>seeing?.(a.name))
 // How tall each picture became is remembered in this browser, so that its place has the right size before it has arrived and nothing below it moves.
 const KEY='jamlow.tall',known:{[k:string]:number}=(()=>{try{return JSON.parse(localStorage.getItem(KEY)??'{}')}catch{return{}}})()
 const key=$derived(`${w.ask}/${a.name}/${Math.round(innerWidth/40)}`)
 let sizes=$state<{[k:string]:number}>({}), tall=$derived(sizes[key]??known[key]??420), come=$derived(here===key)
 // What stands in front of every picture: the page's own look, so that a picture written as plain HTML belongs to the same world, and the parts it can use (picture/). The same file is in the plugin, for Claude to look at a picture before saving it.
 // The frame tells how tall it became; nothing else is read from it. It tells once its own pictures are there, so that it grows only once.
 const tell=`<script>addEventListener('load',()=>new ResizeObserver(()=>parent.postMessage({tall:document.documentElement.offsetHeight},'*')).observe(document.documentElement));addEventListener('message',e=>{if(e.source===parent&&typeof e.data?.wide==='boolean')fit(e.data.wide)})<\/script>`
 // On a wide screen a picture is larger where there is room for it. A scene that ends the picture reaches the edges of its card. In one column what stands in it stays where it was, so the space around the picture (--jam-l, --jam-r, --jam-b) moves into the scene. What a picture has just added is measured in the next frame, once its parts have drawn themselves.
 const fit=`<style>@media(min-width:700px){html.jam-wide body{zoom:${BIG}}}html.jam-wide body{padding:14px 24px 20px}html:not(.jam-wide) .jam-edge{margin:0 calc(-1*var(--jam-r)) calc(-1*var(--jam-b)) calc(-1*var(--jam-l));padding:0 var(--jam-r) 0 var(--jam-l);border-radius:0}html.jam-wide .jam-whole{margin:0 -24px -20px;border-radius:0}</style><script>function fit(wide){document.documentElement.classList.toggle('jam-wide',wide);whole()};function whole(){const s=getComputedStyle(document.body),h=document.documentElement.style;for(const[k,v]of[['--jam-l',s.paddingLeft],['--jam-r',s.paddingRight],['--jam-b',s.paddingBottom]])if(h.getPropertyValue(k)!==v)h.setProperty(k,v);for(const e of document.querySelectorAll('jam-scene')){let n=e,last=e.offsetHeight>0,bare=true;while(last&&n!==document.body){for(let x=n.nextElementSibling;x;x=x.nextElementSibling)if(x.offsetHeight&&getComputedStyle(x).position!=='absolute')last=false;n=n.parentElement;if(n!==document.body&&getComputedStyle(n).padding!=='0px')bare=false}e.classList.toggle('jam-whole',last);e.classList.toggle('jam-edge',last&&bare)}};addEventListener('load',whole);new MutationObserver(()=>requestAnimationFrame(whole)).observe(document,{childList:true,subtree:true,attributes:true,attributeFilter:['hidden','style']})<\/script>`
 const page=(p:string)=>untrack(()=>look+fit+p+`<script>fit(${app.wide})<\/script>`+tell)
 $effect(()=>{frame?.contentWindow?.postMessage({wide:app.wide},'*')})
 const hear=(e:MessageEvent)=>{if(!frame||e.source!==frame.contentWindow||typeof e.data?.tall!=='number')return
  const k=key,n=Math.min(2600,Math.max(120,Math.ceil(e.data.tall))),back=here===k?null:anchor();sizes={...sizes,[k]:n};here=k;if(back)tick().then(back)
  known[k]=n;try{localStorage.setItem(KEY,JSON.stringify(Object.fromEntries(Object.entries(known).slice(-80))))}catch{}}
</script>
<svelte:window onmessage={hear}/>
<Frame options={w.answers.map(a=>a.name)} {at} turn={i=>at=i} {pick} {current} table={several?w.table:undefined}>
{#snippet above()}{#if several&&pick&&a.name===pick&&w.pick?.why}<p class="why"><b>推奨の理由</b>{w.pick.why}</p>{/if}{/snippet}
{#snippet about()}<p>{a.out}</p>{/snippet}
<div class="scene" class:tall={tall>TALL} class:own={/<jam-scene/.test(a.picture??'')}>
 {#if a.picture}{#key at}<div class="held" style:height={tall+'px'}>{#if !come}<p class="load" role="status"><Dino s={0}/>絵を読み込み中</p>{/if}<iframe class:come bind:this={frame} title={`完成イメージ：${a.name}`} sandbox="allow-scripts" srcdoc={page(a.picture)}></iframe></div>{/key}{/if}</div>
</Frame>
<style>
 .scene{background:linear-gradient(var(--cream) 62%,var(--sand) 62% 86%,var(--hill) 86%)}
 .scene.tall{padding-bottom:26px;background:linear-gradient(var(--cream) calc(100% - 26px),var(--sand) calc(100% - 26px) calc(100% - 11px),var(--hill) calc(100% - 11px))}.scene.own{padding-bottom:0;background:var(--cream);overflow:hidden}.own .held{margin-bottom:-1px}/* the part of a pixel left below it where its height is rounded up */
 .why{margin:0 0 10px;padding:9px 13px;border-radius:14px;background:var(--cream);font-size:var(--size-text);line-height:1.5}.why b{display:block;font-size:var(--size-small);color:var(--main)}
 .held{position:relative}iframe{display:block;width:100%;height:100%;border:0;background:transparent;opacity:0}iframe.come{opacity:1}
 .load{position:absolute;inset:0;margin:0;display:grid;place-content:center;justify-items:center;gap:6px;color:var(--main);font-weight:700;font-size:var(--size-small);--dino:62px}
</style>
