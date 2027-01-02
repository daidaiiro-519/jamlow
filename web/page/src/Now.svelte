<script lang="ts">
 // The conditions of a goal that the person judged achieved, with what was found at the last survey (`now`): a record, which nothing counts. How far a goal in use has got is shown by Conds.svelte.
 import StructureView from './Structure.svelte'
 import Sign from './Sign.svelte'
 import Things from './Things.svelte'
 import type {Cond} from './goal'
 let {conds,stateOf,go}:{conds:Cond[];stateOf:(id:string)=>string;go:(id:string)=>void}=$props()
 let open=$state(-1)
 let c=$derived(conds[open]), n=$derived(c?.now), map=$derived(n?.map)
</script>
<section class="now" aria-label="達成条件">
 <div class="tiles" style:--n={Math.min(conds.length,4)}>{#each conds as c,i}<button aria-expanded={open===i} class:on={open===i} aria-label={`${c.name}：達成`} onclick={()=>open=open===i?-1:i}><Sign icon={c.now?.icon} level="good"/><b>{c.now?.short??c.name}</b><i>達成</i><svg class="chev" viewBox="0 0 24 24" aria-hidden="true"><path d="M6 9l6 6 6-6"/></svg></button>{/each}</div>
 {#if c}<div class="more"><h3>{c.name}</h3>{#if n}
  {#if map}{#key c.name}<StructureView s={map} {go} hot={n.hot} made={n.made} title={n.short}/>{/key}{#if n.left.length}<h4>残り</h4>{/if}{/if}
  {#if !map&&n.made?.length}<Things title={n.short} list={n.made}/>{/if}{#if !map&&n.structure&&n.left.length}<h4>残り</h4>{/if}
  <ul>{#each n.have as t}<li><svg viewBox="0 0 24 24" role="img" aria-label="できていること"><circle cx="12" cy="12" r="10" fill="var(--main)"/><path d="M7.500 12l3 3 6-6" fill="none" stroke="var(--white)" stroke-width="2.600" stroke-linecap="round" stroke-linejoin="round"/></svg><span>{t}</span></li>{/each}
  {#each n.left as l}<li><svg viewBox="0 0 24 24" role="img" aria-label="残り"><circle cx="12" cy="12" r="9" fill="var(--white)" stroke="var(--notice)" stroke-width="2.600"/></svg><span>{l.text}</span>{#if l.item}<button onclick={()=>go(l.item!)}>{stateOf(l.item)}</button>{/if}</li>{/each}</ul>{:else}<p>調査前です。</p>{/if}</div>{/if}</section>
<style>
 .tiles{display:grid;grid-template-columns:repeat(var(--n),1fr);gap:6px}.tiles button{display:grid;justify-items:center;align-content:start;gap:4px;min-width:0;border:1px solid var(--line)!important;border-radius:16px!important;background:var(--white);overflow:hidden;padding:0 0 9px!important;color:var(--ink)}.tiles button.on{border-color:var(--main)!important;background:var(--tint);box-shadow:inset 0 0 0 1px var(--main)}
 .tiles .chev{width:18px;margin-top:-1px;transition:transform .2s}.on .chev{transform:rotate(180deg)}.chev path{fill:none;stroke:var(--main);stroke-width:2.4;stroke-linecap:round;stroke-linejoin:round}.tiles b{font-size:var(--size-small);line-height:1.4;color:var(--ink)!important;text-wrap:balance}
 i{font:700 var(--size-note)/1.6 sans-serif;border-radius:9px;padding:1px 8px;white-space:nowrap;background:var(--main);color:var(--white)}
 .more{margin-top:8px;border:1px solid var(--line);border-radius:18px;background:var(--white);padding:13px 14px 10px}h3{margin:0 0 6px;font-size:var(--size-head);color:var(--ink)}
 h4{margin:12px 0 2px;font-size:var(--size-text);color:var(--notice-ink)}
 ul{list-style:none;margin:0;padding:0}li{display:grid;grid-template-columns:22px 1fr auto;gap:9px;align-items:center;font-size:var(--size-text);line-height:1.5;padding:5px 0}li svg{width:21px}li button{min-height:44px;max-width:112px;word-break:keep-all;padding:4px 10px!important;border-radius:14px!important;font-size:var(--size-small)!important;line-height:1.35}.now{scroll-margin-top:66px;padding:10px;background:var(--white)}.more{scroll-margin-top:66px}
</style>
