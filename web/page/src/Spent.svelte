<script lang="ts">
 // What the finished work used. An item's own screen says nothing about it: the person looks at it here, when they look back.
 import Bars from './Bars.svelte'
 import {amount,part,type Spent} from './usage'
 let {s}:{s:Spent}=$props()
 let all=$state(false), shown=$derived(all?s.works:s.works.slice(0,5))
</script>
{#if s.works.length}<div class="card">{#if s.waste}<div class="mean waste">無駄な使用量<b>{part(s.waste.n,s.waste.used)}</b><small>{s.waste.n?amount(s.waste.n):'無駄な読み込みはありません'}</small>{#if s.waste.n}<dl>{#each s.waste.kinds as k (k.name)}<dt>{k.name}</dt><dd>{k.n?amount(k.n).replace('トークン',''):'なし'}</dd><i><i style:width={`${k.n&&Math.max(3,k.n/s.waste.n*100)}%`}></i></i>{/each}</dl>{/if}</div>{:else if s.mean}<p class="mean">1件あたりの平均<b>{amount(s.mean)}</b><small>{s.count}件の実績から計算</small></p>{/if}
 {#each shown as w (w.id)}<section><h3>{w.title}{#if w.more}<small>ほか{w.more}件と同時に実装</small>{/if}</h3>
  {#if w.used}<Bars most={s.most} list={[...(w.estimate?[{name:'見込み',n:w.estimate}]:[]),{name:'実績',n:w.used,again:w.waste??w.reread,waste:w.waste!==undefined,look:'real' as const}]}/>{#if w.waste!==undefined}<p class="again">{w.waste?`うち無駄は${part(w.waste,w.used)}`:'無駄な読み込みはありません'}</p>{:else if w.reread}<p class="again">うち{amount(w.reread)}は、同じ会話の読み直し</p>{/if}{#if w.why}<p>超過の理由：{w.why}</p>{/if}{:else}<p><b>未計測</b>使用量を取得できない環境で実装</p>{/if}</section>{/each}
 {#if s.works.length>5}<button class="wide" onclick={()=>all=!all}>{all?'折りたたむ':`すべて表示（${s.works.length}件）`}</button>{/if}</div>{/if}
<style>
 .card{border:1px solid var(--line);border-radius:18px;background:var(--white);overflow:hidden;padding:0 14px 14px}
 section{padding:12px 0 4px}section+section{border-top:1px solid var(--line)}h3{margin:0 0 6px;font-size:var(--size-body);line-height:1.45;color:var(--ink)}h3 small{display:block;font-size:var(--size-small);font-weight:400;color:var(--sub)}p{margin:0 0 6px;font-size:var(--size-text);line-height:1.6;word-break:auto-phrase}p b{display:block}
 .wide{min-height:48px}.wide{width:100%;margin:8px 0 6px}
 .mean{margin:0 -14px;padding:12px 14px;background:var(--active);font-size:var(--size-small);color:var(--sub)}.mean b{display:block;font-size:var(--size-title);color:var(--ink)}.mean small{display:block;font-size:var(--size-small)}.again{color:var(--sub);font-size:var(--size-small)}
 .waste dl{display:grid;grid-template-columns:1fr auto;margin:0}dt,dd{margin:9px 0 0;font-size:var(--size-text);line-height:1.5;color:var(--ink)}dd{font-weight:700;color:var(--main);text-align:right}.waste i{display:block;grid-column:1/3;height:12px;margin:4px 0 0;border-radius:6px;background:var(--white);overflow:hidden}.waste i i{height:100%;margin:0;background:var(--notice)}
</style>
