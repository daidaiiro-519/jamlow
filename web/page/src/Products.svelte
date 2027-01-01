<script lang="ts">
 // Where the person has several products, home names the one shown here and opens the others. Each has a page of its own.
 import {app} from './state.svelte'
 let open=$state(false)
 const p=$derived(app.products)
</script>
<svelte:window onclick={e=>{if(open&&!(e.target as Element).closest('.products'))open=false}} onkeydown={e=>{if(e.key==='Escape')open=false}}/>
{#if p}<nav class="products" aria-label="プロダクト"><button aria-expanded={open} aria-label={`プロダクトの切り替え、${p.name}を表示中`} onclick={()=>open=!open}><b>{p.name}</b><svg viewBox="0 0 12 8" aria-hidden="true"><path d="M1 1l5 5 5-5" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/></svg></button>{#if open}<ul><li aria-current="page"><b>{p.name}</b><small>表示中</small></li>{#each p.others as o (o.page)}<li><a href={o.page} target="_blank" rel="noopener"><b>{o.name}</b><small>開く</small></a></li>{/each}</ul>{/if}</nav>{/if}

<style>
 nav{margin:0 0 10px}button{display:flex;align-items:center;gap:8px;max-width:100%;min-height:44px;margin:0 0 0 auto;padding:4px 16px!important;border:1px solid var(--outline)!important;border-radius:22px!important;background:var(--white);color:var(--main);text-align:left}b{min-width:0;font-size:var(--size-body);overflow-wrap:anywhere}button b{font-size:var(--size-text)}svg{flex:none;width:12px}[aria-expanded=true] svg{transform:scaleY(-1)}
 ul{display:grid;gap:8px;margin:8px 0 0;padding:0;list-style:none}li,a{box-sizing:border-box;border-radius:14px}li{border:1px solid var(--line);background:var(--white)}li[aria-current],a{display:flex;align-items:center;justify-content:space-between;gap:12px;min-height:50px;padding:6px 16px;color:var(--ink);text-decoration:none}li[aria-current]{border-color:var(--main);background:var(--active);color:var(--main)}small{flex:none;font-size:var(--size-small);font-weight:700;color:var(--notice-ink)}li[aria-current] small{color:var(--main)}a:focus-visible{outline:3px solid var(--focus)}
</style>
