<script lang="ts">
 // The top of home: the session, where everybody works, and the two backlogs beside it. The session comes first and is what the page opens with.
 import Logo from './Logo.svelte'
 import Book from './Book.svelte'
 import Products from './Products.svelte'
 import {app,TABS} from './state.svelte'
 import {go} from './go.svelte'
 import type {Kind} from './query'
 let {at}:{at:'session'|Kind}=$props()
 const press=(k:string)=>{app.draft=null;app.problem='';if(k==='session')go('session');else{app.kind=k as Kind;if(at==='session')go('')}}
</script>
<div class="topline"><p class="brand"><Logo/></p><Book/></div>
<Products/>
<div class="kinds" role="group" aria-label="表示する内容">{#each [['session','セッション'],...Object.entries(TABS)] as [k,t]}<button aria-pressed={at===k} onclick={()=>press(k)}>{t}{#if k!=='session'&&at!=='session'&&at!==k&&app.v.turns(k as Kind)}<i>{app.v.turns(k as Kind)}</i>{/if}</button>{/each}</div>

<style common>
 .topline{display:flex;align-items:center;justify-content:space-between;gap:12px;position:sticky;top:0;z-index:5;background:var(--white);margin:0 calc(-1*var(--side)) 10px;padding:0 var(--side);border-bottom:1px solid var(--line)}
 .brand{display:flex;align-items:center;gap:8px;min-width:0;margin:0;font-size:var(--size-title);font-weight:700;line-height:1.3;color:var(--main);overflow-wrap:anywhere}
 .brand :global(svg){height:32px;width:auto;flex:none;display:block}@media(max-width:339px){.brand :global(svg){height:21px!important}}@media(max-width:374px){.brand :global(svg){height:26px}.topline :global(.hist1){margin-left:8px}.topline :global(.book){font-size:var(--size-small)}.topline :global(.book+.book){margin-left:8px}}
 .kinds{display:grid;grid-template-columns:repeat(3,1fr);gap:4px;background:var(--canvas);border-radius:16px;padding:4px;margin-bottom:10px}
 .kinds button{border:0!important;background:none;border-radius:13px!important;min-height:44px;padding:0 4px!important;font-size:var(--size-body)!important;box-shadow:none!important;white-space:nowrap}
 .kinds button[aria-pressed=true]{background:var(--main)!important;color:var(--white)}
 .kinds i{display:inline-block;min-width:21px;border-radius:11px;background:var(--white);color:var(--main);font:700 var(--size-small)/21px sans-serif;margin-left:6px}
 .topline{gap:0!important}.topline :global(.hist1){margin-left:auto}.topline :global(.book+.book){margin-left:12px}@media(max-width:374px){.topline :global(.hist1){margin-left:8px}.topline :global(.book+.book){margin-left:8px}}
</style>
