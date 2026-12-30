<script lang="ts">
 // Every role of the harness as a signboard: who takes it, how, and what is lost without it. Where two places do the same, they stand side by side.
 import {untrack} from 'svelte'
 import Sign from './Sign.svelte'
 import Dino from './Dino.svelte'
 import type {Role} from './structure'
 let {list}:{list:Role[]}=$props()
 let more=$derived(list.filter(r=>r.join).length), at=$state(untrack(()=>Math.max(0,list.findIndex(r=>r.join)))), r=$derived(list[at])
</script>
<div class="sum"><svg viewBox="0 0 360 84" preserveAspectRatio="none" aria-hidden="true"><path d="M0 26Q80 4 180 20T360 12V84H0Z" fill="var(--sand)"/><path d="M0 44Q90 26 190 38T360 30V84H0Z" fill="var(--hill)"/></svg><Dino s={more?0:4}/><p><b>{#if more}重複する役割が<wbr>{more}件あります{:else}重複する役割は<wbr>ありません{/if}</b><small>点検した役割は{list.length}件</small></p></div>
<div class="tiles">{#each list as t,i (t.name)}<button aria-expanded={at===i} class:on={at===i} onclick={()=>at=i}><Sign icon={t.icon} level={t.join?'part':'good'}/><b>{t.name}</b><i class:join={t.join}>{t.join?'重複':'必要'}</i></button>{/each}</div>
{#key r.name}<section><h3>{r.name}</h3>
 <div class="places" class:two={r.places.length>1}>{#each r.places as p}<div><em>{p.kind}</em><b>{p.name}</b><small>{p.of}</small><p>{p.note}</p><span class:auto={p.auto}>{p.auto?'自動で実行':'Claudeが判断'}</span></div>{/each}</div>
 <dl><dt>{r.join?'重複の内容':'なくした場合'}</dt><dd>{r.why}</dd>{#if r.join}<dt>対応</dt><dd>{r.join}</dd>{/if}</dl></section>{/key}
<style>
 .sum{position:relative;display:grid;grid-template-columns:auto 1fr;gap:14px;align-items:center;min-height:112px;box-sizing:border-box;padding:14px;border-radius:20px;background:var(--cream);overflow:hidden;--dino:72px}.sum>*,.sum>:global(.dino){position:relative}.sum>svg{position:absolute;inset:auto 0 0;width:100%;height:80px}.sum p{margin:0;padding:10px 14px;border-radius:16px;background:var(--white)}.sum p:before{content:'';position:absolute;right:100%;top:50%;margin-top:-7px;border:7px solid transparent;border-right:11px solid var(--white);border-left:0}.sum b{display:block;word-break:keep-all;overflow-wrap:anywhere;font-size:var(--size-head);line-height:1.45;color:var(--main);text-wrap:balance}.sum small{word-break:auto-phrase;font-size:var(--size-text);color:var(--ink)}
 .tiles{display:grid;grid-template-columns:repeat(3,1fr);gap:7px;margin-top:12px}button{display:grid;justify-items:center;align-content:start;gap:4px;min-width:0;border:1px solid var(--line)!important;border-radius:16px!important;background:var(--white);overflow:hidden;padding:0 0 9px!important}button.on{border-color:var(--main)!important;background:var(--tint);box-shadow:inset 0 0 0 1px var(--main)}
 .tiles b{font-size:var(--size-small);line-height:1.4;color:var(--ink)!important;word-break:auto-phrase}i{font:700 var(--size-note)/1.6 sans-serif;border-radius:9px;padding:1px 9px;background:var(--mint);color:var(--main)}i.join{background:var(--notice);color:var(--white)}
 section{margin-top:12px;scroll-margin-top:66px}h3{margin:0 0 8px;font-size:var(--size-title);color:var(--ink)}
 .places{display:grid;gap:8px}.two{grid-template-columns:1fr 1fr}.places div{display:grid;align-content:start;justify-items:start;gap:3px;min-width:0;padding:11px 12px;border:2px solid var(--mascot);border-radius:15px;background:var(--white)}.places b{font-size:var(--size-body);line-height:1.4;color:var(--ink);overflow-wrap:anywhere}.places em{font:700 var(--size-note)/1.6 sans-serif;color:var(--main)}.places small{font-size:var(--size-small);color:var(--sub)}.places p{margin:2px 0 4px;font-size:var(--size-text);line-height:1.5;color:var(--ink)}.places span{margin-top:auto;text-decoration:none;font:700 var(--size-note)/1.6 sans-serif;padding:1px 9px;border-radius:9px;background:var(--cream);color:var(--notice-ink)}.places span.auto{background:var(--mint);color:var(--main)}
 dl{margin:12px 0 4px;padding:11px 13px;border-radius:14px;background:var(--tint)}dt{font-size:var(--size-small);font-weight:700;color:var(--main)}dd{margin:1px 0 0;font-size:var(--size-text);line-height:1.55;color:var(--ink)}dd+dt{margin-top:8px}
</style>
