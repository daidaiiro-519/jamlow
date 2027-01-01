<script lang="ts">
 // Why the work does not move, and what the person is asked for. The button for it stands in the bar at the bottom (next.ts).
 import Bars from './Bars.svelte'
 import DoingView from './Doing.svelte'
 import {app} from './state.svelte'
 import {itemWork,since1,stopOf} from './doing'
 let {it}:{it:NonNullable<typeof app.it>}=$props()
 let begin=$derived(it.stage==='decided'), wait=$derived(app.v.waits(it)), stop=$derived(stopOf(it,app.doing,app.clock)), over=$derived(it.e?.usage?.over), tokens=$derived(!!over&&!over.ok), estimate=$derived(app.v.estimateOf(it.id))
</script>
{#snippet more()}<Bars list={[...(estimate?[{name:'見込み',n:estimate.tokens}]:[]),{name:'今後',n:over!.to,look:'more' as const}]}/><p>理由：{over!.why}</p>{/snippet}
{#snippet asks()}<p>{wait!.text}</p>{/snippet}
{#if wait}<div class="now2"><DoingView title={tokens?'使用量が見込みを超えます':'あなたの操作待ち'} since={since1(wait.at,app.clock)+(tokens?'停止中':'')} d={itemWork(it,app.doing)??{steps:[it.start?.ask?'開始前':'停止中'],step:0,at:wait.at,beat:wait.at}} now={app.clock} asks={tokens?more:asks} wish={app.wished&&{said:app.wished.said,more:app.holding.length-1}}/></div>
{:else if stop?.asked}<p class="asked" role="status">{begin?'開始':'再開'}を依頼しました</p>{:else if !stop}<p class="asked" role="status">完了を伝えました</p>{/if}
<style common>
 p{margin:0;font-size:var(--size-text);line-height:1.6;word-break:auto-phrase}
 .asked{margin:12px 0 0;text-align:center;font-weight:700;color:var(--main)}
</style>
