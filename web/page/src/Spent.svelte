<script lang="ts">
 // What the finished work used. An item's own screen says nothing about it: the person looks at it here, when they look back.
 import Bars from './Bars.svelte'
 import Level from './Level.svelte'
 import {amount,part,totalOf,besides,causeOf,type Spent} from './usage'
 let {s,open}:{s:Spent;open:(id:string)=>void}=$props()
 let all=$state(false), shown=$derived(all?s.works:s.works.slice(0,5)), most=$derived(Math.max(1,...s.works.map(w=>w.load?.total??0)))
</script>
{#if s.heavy.length}<div class="card odd"><div class="mean">いつもの2倍以上の作業<b>{s.heavy.length}件</b><small>いつも：1件あたり{s.usual.total?amount(s.usual.total):`応答${Math.round(s.usual.requests!)}回`}</small></div>
 {#each s.heavy as {id,title,load} (id)}<button data-cause={id} onclick={()=>open(id)}><span><b>{title}</b><i>{load!.times!.toFixed(1)}倍</i></span>{#if load!.by==='used'}<Level n={load!.total!} usual={s.usual.total} {most} over/>{/if}<span><small>{causeOf(load!)&&`原因：${causeOf(load!)}`}</small><svg viewBox="0 0 24 24" aria-hidden="true"><path d="M9 5l7 7-7 7" fill="none" stroke="currentColor" stroke-width="2.600" stroke-linecap="round" stroke-linejoin="round"/></svg></span></button>{/each}</div>{/if}
{#if s.works.length}<div class="card">{#if s.waste}<div class="mean waste">無駄な使用量<b>{part(s.waste.n,s.waste.used)}</b><small>{s.waste.n?amount(s.waste.n):'無駄な読み込みはありません'}</small>{#if s.waste.n}<dl>{#each s.waste.kinds as k (k.name)}<dt>{k.name}</dt><dd>{k.n?amount(k.n).replace('トークン',''):'なし'}</dd><i><i style:width={`${k.n&&Math.max(3,k.n/s.waste.n*100)}%`}></i></i>{/each}</dl>{/if}</div>{:else if s.mean}<p class="mean">1件あたりの平均<b>{amount(s.mean)}</b><small>{s.count}件の実績から計算</small></p>{/if}
 {#if s.usual.total}<Level/>{/if}
 {#each shown as w (w.id)}<section><h3>{w.title}{#if w.more}<small>ほか{w.more}件と同時に実装</small>{/if}</h3>
  {#if s.usual.total&&w.load?.total}<Level n={w.load.total} usual={s.usual.total} {most} over={w.load.times!>=2}/><p class="again">{w.more?'1件あたり':''}{totalOf(w.load)}{besides(w.load.times)}{#if w.waste!==undefined&&w.used}<br>{w.waste?`うち無駄は${part(w.waste,w.used)}`:'無駄な読み込みはありません'}{/if}</p>{#if w.why}<p>超過の理由：{w.why}</p>{/if}
  {:else if w.used}<Bars most={s.most} list={[...(w.estimate?[{name:'見込み',n:w.estimate}]:[]),{name:'実績',n:w.used,again:w.waste??w.reread,waste:w.waste!==undefined,look:'real' as const}]}/>{#if w.waste!==undefined}<p class="again">{w.waste?`うち無駄は${part(w.waste,w.used)}`:'無駄な読み込みはありません'}</p>{:else if w.reread}<p class="again">うち{amount(w.reread)}は、同じ会話の読み直し</p>{/if}{#if w.why}<p>超過の理由：{w.why}</p>{/if}{:else}<p><b>未計測</b>{w.unknown??(w.load?.requests&&w.load.by?`応答の回数は${Math.round(w.load.requests)}回${besides(w.load.times)}`:'使用量を取得できない環境で実装')}</p>{/if}</section>{/each}
 {#if s.works.length>5}<button class="wide" onclick={()=>all=!all}>{all?'折りたたむ':`すべて表示（${s.works.length}件）`}</button>{/if}</div>{/if}
<style>
 .card{border:1px solid var(--line);border-radius:18px;background:var(--white);overflow:hidden;padding:0 14px 14px}
 section{padding:12px 0 4px}section+section{border-top:1px solid var(--line)}h3{margin:0 0 6px;font-size:var(--size-body);line-height:1.45;color:var(--ink)}h3 small{display:block;font-size:var(--size-small);font-weight:400;color:var(--sub)}p{margin:0 0 6px;font-size:var(--size-text);line-height:1.6;word-break:auto-phrase}p b{display:block}
 .wide{min-height:48px}.wide{width:100%;margin:8px 0 6px}
 .mean{margin:0 -14px;padding:12px 14px;background:var(--active);font-size:var(--size-small);color:var(--sub)}.mean b{display:block;font-size:var(--size-title);color:var(--ink)}.mean small{display:block;font-size:var(--size-small)}.again{color:var(--sub);font-size:var(--size-small)}
 .odd{margin-bottom:12px}.odd button{display:block;width:100%;margin:12px 0 0;padding:12px!important;border:1px solid var(--outline)!important;border-radius:14px!important;background:var(--blank);text-align:left;font-weight:400}.odd span{display:flex;align-items:center;justify-content:space-between;gap:8px}.odd button b{font-size:var(--size-body);line-height:1.45;color:var(--ink)}.odd button small{font-size:var(--size-small);color:var(--notice-ink)}.odd svg{width:20px;height:20px;flex:none;color:var(--main)}
 .odd i{flex:none;padding:1px 9px;border-radius:11px;background:var(--notice);color:var(--white);font:700 var(--size-small)/1.6 sans-serif}
 .waste dl{display:grid;grid-template-columns:1fr auto;margin:0}dt,dd{margin:9px 0 0;font-size:var(--size-text);line-height:1.5;color:var(--ink)}dd{font-weight:700;color:var(--main);text-align:right}.waste i{display:block;grid-column:1/3;height:12px;margin:4px 0 0;border-radius:6px;background:var(--white);overflow:hidden}.waste i i{height:100%;margin:0;background:var(--notice)}
</style>
