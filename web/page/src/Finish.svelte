<script lang="ts">
 // The result of checking an item: every condition is a stop of the road to the flag, and the character walks as far as the conditions are met.
 import Dino from './Dino.svelte'
 let {stops,missed}:{stops:number[];missed:number[]}=$props()
 const FLAGS=['var(--mascot-orange)','var(--mascot-yellow)','var(--mascot)','var(--sky-ink)']
 let good=$derived(!missed.length),at=$derived(stops.findIndex(i=>missed.includes(i))),x=(i:number)=>stops.length<2?34:7+i*59/(stops.length-1),to=$derived(good?71:Math.min(x(at),70))
</script>
{#snippet tick(ok:boolean,i:number)}{#if ok}<svg viewBox="0 0 26 26"><path d="M7.500 13.500l4 4 7.500-9"/></svg>{:else}{i+1}{/if}{/snippet}
<div class="finish" class:good>
 {#if good}<svg class="bunting" viewBox="0 0 360 40" preserveAspectRatio="none" aria-hidden="true"><path d="M0 2Q180 34 360 2" fill="none" stroke="var(--wood)" stroke-width="2.500"/>{#each Array(13) as _,i}{@const t=(i+.6)/13.2}{@const px=t*360}{@const py=2+32*2*t*(1-t)}<path d={`M${px-9} ${py-.5}L${px+9} ${py+.5}L${px} ${py+17}Z`} fill={FLAGS[i%4]}/>{/each}</svg>{/if}
 <svg class="land" viewBox="0 0 360 84" preserveAspectRatio="none" aria-hidden="true"><path d="M0 26Q90-6 190 18T360 8V84H0Z" fill="var(--sand)"/><path d="M0 42Q90 22 200 34T360 26V84H0Z" fill="var(--hill)"/><path d="M0 66H360" stroke="var(--cream)" stroke-width="16"/></svg>
 <p>{good?'すべての条件を満たしています':`${missed.length}件の条件を満たしていません`}</p>
 {#if good}<b class="paper" aria-hidden="true">{#each Array(16) as _,i}<s style={`left:${4+i*6}%;background:${FLAGS[(i*3)%4]};animation-delay:${(i*7%16)/10+1.4}s`}></s>{/each}</b>{/if}
 {#each stops as c,i (c)}{@const ok=!missed.includes(c)}<u class:no={!ok} style={`left:${x(i)}%;animation-delay:${.25+i*1.1/stops.length}s`} aria-hidden="true">{@render tick(ok,c)}</u>{/each}
 <svg class="flag" viewBox="0 0 34 64" aria-hidden="true"><path d="M7 4V62" stroke="var(--main)" stroke-width="4" stroke-linecap="round"/><path d="M9 6H31L25 15L31 24H9Z" fill={good?'var(--mascot-orange)':'var(--off)'}/></svg>
 <div class="who" style={`--to:${to}%`}><Dino s={good?4:2}/></div>
</div>
<style>
 .finish{position:relative;height:142px;margin-top:8px;border-radius:18px;background:linear-gradient(var(--sky),var(--cream) 62%);overflow:hidden;--dino:74px}.finish.good{height:182px}
 .bunting{position:absolute;left:0;top:0;width:100%;height:40px}.land{position:absolute;left:0;bottom:0;width:100%;height:84px}
 p{position:absolute;z-index:2;left:0;right:0;top:12px;margin:0;text-align:center;font-size:var(--size-title);font-weight:800;line-height:1.4;color:var(--mascot-ink)}.good p{top:42px}
 u{position:absolute;z-index:3;bottom:7px;margin:0 0 0 -11px!important;width:22px;height:22px;border-radius:50%;display:grid;place-items:center;background:var(--main);color:var(--white);box-shadow:0 0 0 2px var(--white);font:700 var(--size-small)/1 sans-serif;text-decoration:none;animation:pop .35s backwards}u.no{background:var(--notice);box-shadow:0 0 0 3px var(--white),0 0 0 5px var(--notice)}u svg{width:22px}u path{fill:none;stroke:var(--white);stroke-width:3;stroke-linecap:round;stroke-linejoin:round}
 .flag{position:absolute;right:4.500%;bottom:17px;width:34px;height:64px}
 .who{position:absolute;z-index:2;left:var(--to);bottom:16px;width:74px;margin-left:-37px;animation:go 1.6s cubic-bezier(.45,.05,.5,1)}.who :global(.dn){animation:hop .32s 5}
 .paper{position:absolute;inset:0;pointer-events:none}s{position:absolute;top:-12px;width:7px;height:11px;border-radius:2px;opacity:0;animation:fall 2.6s linear 3}
 @keyframes go{from{left:-14%}}@keyframes hop{50%{transform:translateY(-6px) rotate(3deg)}}@keyframes pop{from{transform:scale(0)}70%{transform:scale(1.25)}}@keyframes fall{0%{opacity:1;transform:none}85%{opacity:1}100%{opacity:0;transform:translate(14px,190px) rotate(420deg)}}
 @media(prefers-reduced-motion:reduce){.who,u,s,.who :global(.dn){animation:none!important}}
</style>
