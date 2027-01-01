<script lang="ts">
 // Asked once more before a draft of the goal is adopted, as for an item.
 import Unkept from '../Unkept.svelte'
 import {pressGoal} from '../act.svelte'
 import {added,goalName,removed,sortOf} from '../goal'
 import {app} from '../state.svelte'
 const g=$derived(app.goal!),sort=$derived(sortOf(g)),act=$derived(sort==='add'?'追加する':sort==='change'?'変更案を採用':'採用する'),names=$derived([...added(g),...(sort==='change'?removed(g):[])].map(c=>c.name))
 const close=()=>{if(!app.sending&&!app.halfway)app.asking=''}
</script>
 <!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_static_element_interactions -->
 <div class="veil" onclick={close}></div>
 <div class="sheet" role="dialog" aria-modal="true" aria-label="ゴール案の採用" tabindex="-1" bind:this={app.sheet}><h2>{sort==='add'?'達成条件の追加':sort==='change'?'ゴールの変更':'ゴール案の採用'}</h2>
  <p><b>{sort==='fresh'?g.next!.text:names.join('、')||g.next!.text}</b><small>採用すると、{goalName(app.kind)}{sort==='add'?'の達成条件に追加されます':'になります'}。</small></p>{#if app.problem}<p class="problem" role="alert">{app.problem}</p>{/if}
  {#if app.stuck}<Unkept inside={()=>app.asking=''}/>{/if}{#if !app.stuck||app.stuck.stage==='back'}<div class="two"><button class="re" data-hold={!!app.sending||undefined} onclick={close}>キャンセル</button><button class="go" data-hold={!!app.sending||undefined} onclick={e=>pressGoal('adopt',e)}>{act}</button></div>{/if}</div>

<style common>
</style>
