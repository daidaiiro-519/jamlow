<script lang="ts">
 import Why from '../Why.svelte'
 import Unkept from '../Unkept.svelte'
 import {pressGoal} from '../act.svelte'
 import {app} from '../state.svelte'
</script>
 <!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_static_element_interactions -->
 <div class="veil" onclick={()=>{if(!app.sending&&!app.halfway)app.lacking=false}}></div>
 <div class="sheet" role="dialog" aria-modal="true" aria-label="足りない点" tabindex="-1" bind:this={app.sheet}><h2>まだ足りない</h2><p><small>ゴールを継続し、Claudeが達成条件の追加案を作成します。</small></p>
  <Why bind:text={app.why} label="足りない点" hint="" place="足りない点を入力"/>{#if app.problem}<p class="problem" role="alert">{app.problem}</p>{/if}
  {#if app.stuck}<Unkept inside={()=>app.lacking=false}/>{/if}{#if !app.stuck||app.stuck.stage==='back'}<div class="two"><button class="re" data-hold={!!app.sending||undefined} onclick={()=>app.lacking=false}>キャンセル</button><button class="go" data-hold={!!app.sending||undefined} disabled={!app.why.trim()} onclick={e=>pressGoal('lack',e)}>送信する</button></div>{/if}</div>

<style common>
</style>
