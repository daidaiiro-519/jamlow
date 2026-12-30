<script lang="ts">
 // Opens over the screen in use, so what is being judged stays where it was.
 import {onMount} from 'svelte'
 import Terms from './Terms.svelte'
 import PrincipleList from './PrincipleList.svelte'
 import OwnPrinciples from './OwnPrinciples.svelte'
 import {all} from './principles'
 let {close}:{close:()=>void}=$props()
 let tab=$state(0), shut:HTMLButtonElement, box:HTMLElement
 onMount(()=>{const from=document.activeElement as HTMLElement|null;shut.focus({preventScroll:true});return()=>from?.focus?.({preventScroll:true})})
 const names=['プロダクトの原則',all.title,'用語集'], words=$derived(tab===2)
</script>
<svelte:window onkeydown={e=>{if(e.key==='Escape')close()}}/>
<div class="veil" onclick={close} aria-hidden="true"></div>
<div class="sheet2" role="dialog" aria-modal="true" aria-label={names[tab]} tabindex="-1">
 <div class="head"><h2>{names[tab]}</h2><button bind:this={shut} onclick={close}>閉じる</button></div>
 <div class="tabs" role="group" aria-label="表示する内容">{#each ['プロダクト','共通','用語集'] as t,i}<button aria-pressed={tab===i} onclick={()=>{tab=i;box.scrollTop=0}}>{t}</button>{/each}</div>
 <div class="in" class:wide={!words} class:own={!tab} bind:this={box}>{#if words}<Terms/>{:else if !tab}<OwnPrinciples/>{:else}<PrincipleList/>
  <small>{all.source}（{new Date(all.at).toLocaleDateString('ja-JP',{month:'numeric',day:'numeric'})}に照合）</small>{/if}</div>
</div>
<style>
 .veil{position:fixed;inset:0;z-index:40;background:var(--veil)}
 .sheet2{position:fixed;z-index:41;left:0;right:0;bottom:0;top:52px;max-width:620px;margin:auto;display:flex;flex-direction:column;background:var(--white);border-radius:22px 22px 0 0;box-shadow:0 -10px 34px var(--shade-soft);padding:4px 14px 0;box-sizing:border-box;outline:0;animation:up .2s}
 button{font:inherit;cursor:pointer;color:var(--main)}button:focus-visible{outline:2px solid var(--focus);outline-offset:-2px}
 .head{display:flex;justify-content:space-between;align-items:center;flex:none}h2{font-size:var(--size-title);margin:6px 0}.head button{border:0;background:none;min-height:44px;padding:0 8px;font-size:var(--size-text);font-weight:600}
 .tabs{flex:none;display:grid;grid-template-columns:repeat(3,1fr);gap:4px;background:var(--tint);border-radius:14px;padding:4px}.tabs button{border:0;border-radius:11px;background:none;min-height:44px;font-size:var(--size-text);font-weight:700}.tabs button[aria-pressed=true]{background:var(--main);color:var(--white)}
 .in{flex:1;min-height:0;overflow:auto;overscroll-behavior:contain;padding:4px 0 calc(10px + env(safe-area-inset-bottom))}.in.wide{margin:8px -14px 0;padding-top:0;border-top:1px solid var(--line)}.in :global(h1){display:none}.in>small{display:block;margin-top:10px;font-size:var(--size-small);color:var(--sub)}.in.wide>small{padding:0 14px}.in.own{padding-bottom:0}
 /* While a condition is checked, its band stays in reach below. */
 :global(html:has(.walking)) .veil{z-index:18}:global(html:has(.walking)) .sheet2{z-index:19;bottom:292px;border-radius:22px}
 @keyframes up{from{opacity:0;transform:translateY(30px)}}@media(prefers-reduced-motion:reduce){.sheet2{animation:none}}
</style>
