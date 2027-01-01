<script lang="ts">
 // Why the work does not move, and the one thing the person can do about it.
 import Bars from './Bars.svelte'
 import DoingView from './Doing.svelte'
 import {app} from './state.svelte'
 import {talkTo} from './go.svelte'
 import {goOn,resume} from './act.svelte'
 import {itemWork,since1,stopOf,waitOf} from './doing'
 let {it}:{it:NonNullable<typeof app.it>}=$props()
 let begin=$derived(it.stage==='decided'), wait=$derived(waitOf(it,app.doing)), stop=$derived(stopOf(it,app.doing,app.clock)), over=$derived(it.e?.usage?.over), tokens=$derived(!!over&&!over.ok), estimate=$derived(app.v.estimateOf(it.id))
</script>
{#snippet more()}<Bars list={[...(estimate?[{name:'見込み',n:estimate.tokens}]:[]),{name:'今後',n:over!.to,look:'more' as const}]}/><p>理由：{over!.why}</p><div class="two"><button data-hold={!!app.sending||undefined} onclick={()=>talkTo(app.place)}>相談する</button><button class="go" data-hold={!!app.sending||undefined} disabled={!app.ready} onclick={goOn}>続行する</button></div>{/snippet}
{#snippet asks()}<p>{wait!.text}</p>{#if it.start?.ask}<button class="go one" data-hold={!!app.sending||undefined} disabled={!app.ready} onclick={e=>resume('',e)}>開始する</button>{/if}{/snippet}
{#if wait}<div class="now2"><DoingView title={tokens?'使用量が見込みを超えます':'あなたの操作待ち'} since={since1(wait.at,app.clock)+(tokens?'停止中':'')} d={itemWork(it,app.doing)??{steps:[it.start?.ask?'開始前':'停止中'],step:0,at:wait.at,beat:wait.at}} now={app.clock} asks={tokens?more:asks} wish={app.wished&&{said:app.wished.said,more:app.holding.length-1}}/></div>
{:else if stop?.asked}<p class="asked" role="status">{begin?'開始':'再開'}を依頼しました</p>
{:else if stop}<button class="wide" data-hold={!!app.sending||undefined} disabled={!app.ready} onclick={e=>resume(stop!.stage,e)}>{begin?'開始':'再開'}を依頼</button>{/if}
<style common>
 p{margin:0;font-size:var(--size-text);line-height:1.6;word-break:auto-phrase}
 .one{width:100%;min-height:48px;margin:11px 0 0;border-radius:26px!important}
 .two{display:grid;grid-template-columns:1fr 1fr;gap:9px;margin-top:11px}.two button{min-height:48px;margin:0;padding:8px 4px!important;border-radius:26px!important}.asked{margin:12px 0 0;text-align:center;font-weight:700;color:var(--main)}
</style>
