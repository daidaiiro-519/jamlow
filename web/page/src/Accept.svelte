<script lang="ts">
 // The conditions for accepting an item. In one column each opens in its place; on a wide screen they stand side by side along the road, and the chosen one opens below.
 import Result from './Result.svelte'
 import {matches} from './send'
 import {app} from './state.svelte'
 import {labels} from './phrases'
 let {accept}:{accept:NonNullable<typeof app.w>['accept']}=$props()
 let on=$state(-1)
 const press=(e:Event,i:number)=>{if(!app.wide)return;e.preventDefault();on=on===i?-1:i}
</script>
{#snippet body(i:number)}{@const c=accept[i]}{@const r=app.v.runOf(app.open,i)}{@const ok=r?matches(r):app.proven&&!!c.how}<dl>{#each [['前提',c.given,'M5 7h14M5 12h14M5 17h8'],['操作',c.do,'M9 11V5.500a1.500 1.500 0 0 1 3 0V11l5 1.200c1.300.3 2 1.200 1.800 2.500L18 20h-7l-4.500-5c-.9-1 .5-2.300 1.500-1.500l1 .8'],['期待する結果',c.see,'M6 21V4M6 5h11l-2.500 4L17 13H6'],...(ok&&!r?[['検証結果',c.how!,'M5 12.500l4.500 4.500L19 7']]:[])] as [name,text,d]}<div class:see={name==='期待する結果'}><svg viewBox="0 0 24 24" aria-hidden="true"><path {d}/></svg><dt>{name}</dt><dd>{text}</dd></div>{/each}</dl>{#if r}<div class="res"><Result shots={app.shots[app.open]} run={r} see={c.see}/></div>{/if}{/snippet}
<ul class="accept">{#each accept as c,i}{@const r=app.v.runOf(app.open,i)}{@const ok=r?matches(r):app.proven&&!!c.how}{@const part=ok&&!!r?.rest}<li class:on={app.wide&&on===i}><details><summary aria-expanded={app.wide?on===i:undefined} onclick={e=>press(e,i)}><u class:ok={ok&&!part} aria-hidden="true">{i+1}</u><span>{#if app.wide}{#each labels(c.name) as f}<i>{f}</i>{/each}{:else}{c.name}{/if}</span>{#if part}<em class="ng">一部未検証</em>{:else if ok}<em aria-label="検証済み">✓</em>{:else if r}<em class="ng">✕ 不一致</em>{/if}</summary>{#if !app.wide}{@render body(i)}{/if}</details></li>{/each}<li class="flagged" aria-hidden="true"><svg viewBox="0 0 34 38"><path d="M8 36V4" stroke="var(--main)" stroke-width="3" stroke-linecap="round"/><path d="M9 5h20l-5 7 5 7H9Z" fill="var(--gold)"/></svg></li></ul>
{#if app.wide&&on>=0}<div class="accept opened">{@render body(on)}</div>{/if}

<style common>
 .accept summary{display:flex;align-items:center;gap:11px;min-height:46px;list-style:none;cursor:pointer;color:var(--ink);font-size:var(--size-head);font-weight:600}
 .accept summary::-webkit-details-marker{display:none}
 .accept summary span{flex:1}
 .accept summary em{font:700 var(--size-head)/1.5 sans-serif;color:var(--main)}
 .accept summary em.ng{color:var(--notice-ink);font-size:var(--size-small);white-space:nowrap}
 .accept summary:after{margin:0 2px 5px!important}
 .accept u{margin:0;width:26px;height:26px;font-size:var(--size-text)}
 .accept u:not(.ok){background:var(--white);color:var(--main);box-shadow:inset 0 0 0 2px var(--outline)}
 .res{margin-left:37px}
 .accept{list-style:none;margin:0;padding:0}
 .accept li{position:relative}
 .accept li:not(.flagged)::before{content:'';position:absolute;left:14px;top:36px;bottom:-18px;border-left:3px dotted var(--hill)}
 .accept summary u{position:relative}
 .accept summary span{line-height:1.45;padding:9px 0}
 .accept .flagged{height:44px}
 .flagged svg{position:absolute;left:5px;top:4px;width:34px;background:var(--white)}
 .accept dl{margin:0 0 12px 42px;border-radius:16px;overflow:hidden;background:var(--tint)}
 .accept dl div{display:grid;grid-template-columns:30px 1fr;gap:0 10px;padding:9px 12px;font-size:var(--size-text);line-height:1.55}
 .accept dl div+div{border-top:2px solid var(--white)}
 .accept dl svg{grid-row:1/3;width:30px;padding:6px;box-sizing:border-box;border-radius:10px;background:var(--white)}
 .accept dl path{fill:none;stroke:var(--main);stroke-width:2;stroke-linecap:round;stroke-linejoin:round}
 .accept dt{color:var(--sub);font-size:var(--size-small)}
 .accept dd{margin:0;grid-column:2}
 .accept .see{background:var(--cream)}
 .accept .see dd{font-weight:700}
</style>
