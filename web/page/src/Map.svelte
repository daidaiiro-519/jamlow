<script lang="ts">
 // The parts of the product and how they work together, drawn the way the pictures of the items are: the hills, cards with a face where someone works, frames around what belongs together.
 // Everything comes from data. With `press` a part can be opened. A link with a word (`mark`) is a relation, drawn as a line without arrows.
 import {figure} from './Figure.svelte'
 import type {Structure,Part} from './structure'
 let {s,hot,press,now='',label='構成図'}:{s:Pick<Structure,'parts'|'links'|'areas'|'flow'>;hot?:string[];press?:(id:string)=>void;now?:string;label?:string}=$props()
 let W=$state(330), k=$derived(W/360), off=$derived(new Set(s.parts.filter(p=>p.off).map(p=>p.id))), H=$derived(Math.max(...[...s.parts,...(s.areas??[])].map(p=>p.box[1]+p.box[3]))+14)
 const at=([x,y,w,h]:number[])=>`left:${x/3.6}%;top:${y}px;width:${w/3.6}%;height:${h}px`
 // The line ends inside its arrow, so that its square end never shows beside the tip.
 const line=(path:number[][],tips:boolean)=>{const p=path.map(([x,y])=>[x*k,y]),cut=([x,y]:number[],[a,b]:number[])=>{const d=Math.hypot(a-x,b-y);return d>12?[x+(a-x)*5/d,y+(b-y)*5/d]:[x,y]};return'M'+p.map((q,i)=>(tips&&(i===p.length-1||!i&&!s.flow)?cut(q,p[i?i-1:1]):q).join(' ')).join('L')}
 const mid=(path:number[][])=>{const a=path[0],b=path.at(-1)!;return`left:${(a[0]+b[0])/7.2}%;top:${(a[1]+b[1])/2}px`}
 // A long name in a small box: first smaller letters, then without the picture, then without the second line, which is in the details below.
 const fit=(_:number,__:Part)=>(e:HTMLElement)=>{const q=e.parentElement!;delete q.dataset.fit;for(let i=1;i<4&&q.clientHeight&&(e.offsetHeight>q.clientHeight+3||q.scrollWidth>q.clientWidth+1);i++)q.dataset.fit=String(i)}
</script>
{#snippet inside(p:Part)}{#if p.art}<svg viewBox="-28 -52 56 56" aria-hidden="true">{@render figure(p.art)}</svg>{/if}<span {@attach fit(W,p)}><b>{p.name}</b>{#if p.sub}<small>{p.sub}</small>{/if}</span>{#if p.tag}<em>{p.tag}</em>{/if}{/snippet}
<div class="map" bind:clientWidth={W} style:height={H+'px'} role="group" aria-label={label}>
 <svg class="land" viewBox={`0 0 ${W} ${H}`} aria-hidden="true"><circle cx={W*.88} cy="26" r="11" fill="var(--sun)"/><path d={`M0 ${H*.42}Q${W*.3} ${H*.36} ${W*.6} ${H*.41}T${W} ${H*.38}V${H}H0Z`} fill="var(--sand)"/><path d={`M0 ${H-34}Q${W*.28} ${H-52} ${W*.6} ${H-34}T${W} ${H-42}V${H}H0Z`} fill="var(--hill)"/></svg>
 {#each s.areas??[] as a}<div class="area" style={at(a.box)}><b>{a.name}{a.version?` ${a.version}`:''}</b></div>{/each}
 <svg class="land" viewBox={`0 0 ${W} ${H}`} aria-hidden="true"><defs>{#each [{i:'g',c:'var(--wire)',w:10},{i:'o',c:'var(--main)',w:12}] as {i,c,w}}<marker id={'m'+i} viewBox="0 0 8 8" refX={8-40/w} refY="4" markerWidth={w} markerHeight={w} markerUnits="userSpaceOnUse" orient="auto-start-reverse"><path d="M0 0L8 4L0 8Z" fill={c}/></marker>{/each}</defs>
  {#each s.links as l}{@const no=l.ends.some(i=>off.has(i))}{@const on=!no&&l.ends.includes(now)}{@const tip=no||l.mark?undefined:`url(#m${on?'o':'g'})`}<path d={line(l.path,!!tip)} class="road" class:off={no} class:on marker-end={tip} marker-start={s.flow?undefined:tip}/>{/each}</svg>
 {#each s.links as l}{#if l.mark&&l.path.length>1}<i style={mid(l.path)}>{l.mark}</i>{/if}{/each}
 {#each s.parts as p (p.id)}{#if press&&!p.person}<button class="part" data-part={p.id} class:up={p.box[3]>66} class:hot={hot?.includes(p.id)} class:dim={hot&&!hot.includes(p.id)} class:off={p.off} aria-expanded={now===p.id} style={at(p.box)} onclick={()=>press!(p.id)}>{@render inside(p)}</button>
 {:else}<div class="part" class:up={p.box[3]>66} class:person={p.person} class:hot={hot?.includes(p.id)} class:dim={hot&&!hot.includes(p.id)} class:off={p.off} style={at(p.box)}>{@render inside(p)}</div>{/if}{/each}
</div>
<style>
 .map{scroll-margin-top:66px;position:relative;border-radius:16px;overflow:hidden;background:var(--cream)}.land{position:absolute;inset:0;width:100%;height:100%}
 .area{position:absolute;box-sizing:border-box;border:4px solid var(--area);border-radius:20px;background:var(--mint);text-align:center;font-size:var(--size-small);padding-top:3px}
 .road{fill:none;stroke:var(--wire);stroke-width:2;stroke-linejoin:round}.road.on{stroke:var(--main);stroke-width:4}.road.off{stroke:var(--notice);stroke-width:2.5;stroke-dasharray:4 5}
 .part{position:absolute;display:flex;align-items:center;justify-content:center;gap:7px;text-align:center;box-sizing:border-box;padding:0 5px!important;border:3px solid var(--mascot)!important;border-radius:15px!important;background:var(--white);color:var(--ink)!important;line-height:1.3}.part svg{flex:none;width:32px;height:32px}.up{flex-direction:column;gap:2px}.up svg{width:38px;height:36px}
 span{min-width:0}b{display:block;font-size:var(--size-small);color:inherit!important;word-break:keep-all;overflow-wrap:anywhere;white-space:pre-line}small{display:block;font-size:var(--size-note);font-weight:400;word-break:auto-phrase;overflow-wrap:anywhere}em{font:700 var(--size-note)/1.6 sans-serif;padding:1px 9px;border-radius:12px;background:var(--notice);color:var(--white);white-space:nowrap;margin-left:4px;flex:none}
 .map :global([data-fit]){line-height:1.2}.map :global([data-fit] b){font-size:var(--size-note);white-space:normal}.map :global([data-fit='3'] b){letter-spacing:-.05em}.map :global([data-fit]:not([data-fit='1']) svg),.map :global([data-fit='3'] small){display:none}
 i{position:absolute;transform:translate(-50%,-50%);z-index:1;padding:4px 6px;border-radius:9px;background:var(--main);color:var(--white);font:700 var(--size-note)/1 sans-serif;white-space:nowrap}
 .person{border-color:var(--person)!important;border-radius:30px!important}.off{border:2.5px dashed var(--notice)!important;background:var(--blank)}.off small{color:var(--notice-ink);font-weight:700}
 .part[aria-expanded=true]{border-color:var(--main)!important;background:var(--mint-deep);box-shadow:inset 0 0 0 1px var(--main)!important}
 @media(max-width:350px){.part{gap:5px;padding:0 2px!important}.part svg{width:26px;height:28px}.part em{padding:1px 3px;margin-left:0}.part em,small{letter-spacing:-.05em}}
 .hot{border-color:var(--notice)!important;background:var(--peach)}.dim{border-color:var(--off)!important;background:var(--blank);color:var(--sub)!important}.dim svg{opacity:.5}.dim em{background:var(--gray)}
 button:focus-visible{outline:2px solid var(--focus);outline-offset:2px}
</style>
