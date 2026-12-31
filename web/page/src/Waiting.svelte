<script lang="ts">
 // Why the work does not move, and the one thing the person can do about it.
 import Bars from './Bars.svelte'
 import Wished from './Wished.svelte'
 import {app} from './state.svelte'
 import {talkTo} from './go.svelte'
 import {goOn,resume} from './act.svelte'
 import {since1,stopOf,waitOf} from './doing'
 let {it}:{it:NonNullable<typeof app.it>}=$props()
 let wait=$derived(waitOf(it,app.doing)), stop=$derived(stopOf(it,app.doing,app.clock)), over=$derived(it.e?.usage?.over), estimate=$derived(app.v.estimateOf(it.id))
</script>
{#snippet wish()}{#if app.wished}<section class="wish"><Wished said={app.wished.said} more={app.holding.length-1}/></section>{/if}{/snippet}
{#if wait&&over&&!over.ok}<section class="hold"><h3>使用量が見込みを超えます</h3><Bars list={[...(estimate?[{name:'見込み',n:estimate.tokens}]:[]),{name:'今後',n:over.to,look:'more' as const}]}/><p>理由：{over.why}</p><small>{since1(over.at,app.clock)}停止中</small>{@render wish()}<div><button data-hold={!!app.sending||undefined} onclick={()=>talkTo(app.place)}>相談する</button><button class="go" data-hold={!!app.sending||undefined} disabled={!app.ready} onclick={goOn}>続行する</button></div></section>
{:else if wait}<section class="hold"><h3>あなたの操作待ち</h3><p>{wait.text}</p><small>{since1(wait.at,app.clock)}</small>{@render wish()}</section>
{:else if stop?.asked}<p class="asked" role="status">再開を依頼しました</p>
{:else if stop}<button class="wide" data-hold={!!app.sending||undefined} disabled={!app.ready} onclick={e=>resume(stop!.stage,e)}>再開を依頼</button>{/if}
<style common>
 .wish{margin-top:11px}.hold{margin:12px 0 0;padding:13px 14px;border-radius:18px;background:var(--cream)}h3{margin:0 0 7px;font-size:var(--size-head);color:var(--main);word-break:auto-phrase}p{margin:0;font-size:var(--size-text);line-height:1.6;word-break:auto-phrase}small{display:block;margin-top:5px;color:var(--sub);font-size:var(--size-small)}
 .hold>div{display:grid;grid-template-columns:1fr 1fr;gap:9px;margin-top:11px}.hold>div button{min-height:48px;margin:0;padding:8px 4px!important;border-radius:26px!important}.asked{margin:12px 0 0;text-align:center;font-weight:700;color:var(--main)}
</style>
