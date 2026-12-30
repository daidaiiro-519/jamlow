<script lang="ts">
 // How far the product is towards each condition of its goal. Everything shown comes from `now` in the goal's own conditions,
 // so another goal brings its own pictures. Claude writes it after a real survey; what remains only shows how it stands: Claude makes the items, the person is never asked to (the user, 2026-12-27: 「何をさせたいのかわからない」).
 import {untrack} from 'svelte'
 import StructureView from './Structure.svelte'
 import Sign from './Sign.svelte'
 import Things from './Things.svelte'
 import type {Cond} from './goal'
 let {conds,stateOf,go,past=false}:{past?:boolean;conds:Cond[];stateOf:(id:string)=>string;go:(id:string)=>void}=$props()
 const L={good:'良好',part:'途中',none:'未着手'}
 // A goal the person has judged achieved has no condition still under way, whatever was left when it was surveyed.
 const levelOf=(c:Cond)=>past?'達成':c.now?L[c.now.level]:'調査前'
 // The first one stands open, so that it can be seen what the others hold.
 let open=$state(untrack(()=>past)?-1:0)
 let day=$derived(new Date(Math.max(...conds.map(c=>c.now?.at??0))).toLocaleDateString('ja-JP',{year:'numeric',month:'numeric',day:'numeric'}))
 let c=$derived(conds[open]), n=$derived(c?.now), map=$derived(n?.map)
</script>
<section class="now" class:past aria-label={past?'達成条件':'達成状況'}>{#if !past}<h2>達成状況<small>{day}に調査</small></h2>{/if}
 <div class="tiles" style:--n={Math.min(conds.length,4)}>{#each conds as c,i}<button aria-expanded={open===i} class:on={open===i} aria-label={`${c.name}：${levelOf(c)}`} onclick={()=>open=open===i?-1:i}><Sign icon={c.now?.icon} level={past?'good':c.now?.level??'none'}/><b>{c.now?.short??c.name}</b><i class={past?'good':c.now?.level??'none'}>{levelOf(c)}</i><svg class="chev" viewBox="0 0 24 24" aria-hidden="true"><path d="M6 9l6 6 6-6"/></svg></button>{/each}</div>
 {#if c}<div class="more"><h3>{c.name}</h3>{#if n}
  {#if map}{#key c.name}<StructureView s={map} {go} hot={n.hot} made={n.made} title={n.short}/>{/key}{#if n.left.length}<h4>残り</h4>{/if}{/if}
  {#if !map&&n.made?.length}<Things title={n.short} list={n.made}/>{/if}{#if !map&&n.structure&&n.left.length}<h4>残り</h4>{/if}
  <ul>{#each n.have as t}<li><svg viewBox="0 0 24 24" role="img" aria-label="できていること"><circle cx="12" cy="12" r="10" fill="var(--main)"/><path d="M7.500 12l3 3 6-6" fill="none" stroke="var(--white)" stroke-width="2.600" stroke-linecap="round" stroke-linejoin="round"/></svg><span>{t}</span></li>{/each}
  {#each n.left as l}<li><svg viewBox="0 0 24 24" role="img" aria-label="残り"><circle cx="12" cy="12" r="9" fill="var(--white)" stroke="var(--notice)" stroke-width="2.600"/></svg><span>{l.text}</span>{#if l.item}<button onclick={()=>go(l.item!)}>{stateOf(l.item)}</button>{:else if !past}<em>未着手</em>{/if}</li>{/each}</ul>{:else}<p>調査前です。</p>{/if}</div>{/if}</section>
<style>
 .now{margin-top:18px}h2{display:flex;justify-content:space-between;align-items:baseline;font-size:var(--size-head);color:var(--main);margin:0 0 8px}h2 small{font-size:var(--size-small);font-weight:400;color:var(--sub)}
 .tiles{display:grid;grid-template-columns:repeat(var(--n),1fr);gap:6px}.tiles button{display:grid;justify-items:center;align-content:start;gap:4px;min-width:0;border:1px solid var(--line)!important;border-radius:16px!important;background:var(--white);overflow:hidden;padding:0 0 9px!important;color:var(--ink)}.tiles button.on{border-color:var(--main)!important;background:var(--tint);box-shadow:inset 0 0 0 1px var(--main)}
 .tiles .chev{width:18px;margin-top:-1px;transition:transform .2s}.on .chev{transform:rotate(180deg)}.chev path{fill:none;stroke:var(--main);stroke-width:2.4;stroke-linecap:round;stroke-linejoin:round}.tiles b{font-size:var(--size-small);line-height:1.4;color:var(--ink)!important;text-wrap:balance}
 i{font:700 var(--size-note)/1.6 sans-serif;border-radius:9px;padding:1px 8px;white-space:nowrap}.good{background:var(--main);color:var(--white)}.part{background:var(--cream);color:var(--notice-ink)}.none{background:var(--white);color:var(--sub);box-shadow:inset 0 0 0 1.5px var(--outline)}
 .more{margin-top:8px;border:1px solid var(--line);border-radius:18px;background:var(--white);padding:13px 14px 10px}h3{margin:0 0 6px;font-size:var(--size-head);color:var(--ink)}
 h4{margin:12px 0 2px;font-size:var(--size-text);color:var(--notice-ink)}
 ul{list-style:none;margin:0;padding:0}li{display:grid;grid-template-columns:22px 1fr auto;gap:9px;align-items:center;font-size:var(--size-text);line-height:1.5;padding:5px 0}li svg{width:21px}li em{font-style:normal;font-size:var(--size-small);color:var(--sub);white-space:nowrap}li button{min-height:44px;max-width:112px;word-break:keep-all;padding:4px 10px!important;border-radius:14px!important;font-size:var(--size-small)!important;line-height:1.35}.now{scroll-margin-top:66px}.past{margin:0;padding:10px;background:var(--white)}.more{scroll-margin-top:66px}
</style>
