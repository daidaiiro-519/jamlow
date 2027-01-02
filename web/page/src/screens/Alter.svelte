<script lang="ts">
 import {ask} from '../go.svelte'
 import {app} from '../state.svelte'
 let {it,w}:{it:NonNullable<typeof app.it>;w:NonNullable<typeof app.w>}=$props()
 const pick=(f:(e:Event)=>void)=>(e:Event)=>{app.altering=false;f(e)}
</script>
 <!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_static_element_interactions -->
 <div class="veil" onclick={()=>app.altering=false}></div>
 <div class="sheet" role="dialog" aria-modal="true" aria-label="採用した案の変更"><h2>採用した案の変更</h2><p><b>{it.a?.name}</b></p><div class="opts">
   <button onclick={pick(()=>ask('open'))}><b>採用の判断に戻す</b><small>採用を取り消し、後で改めて判断</small></button>
   <button onclick={pick(()=>ask('new'))}><b>新しい案を依頼</b><small>適した案がない場合</small></button>
   <button onclick={pick(()=>{app.writing=true;app.why=it.reason})}><b>採用理由を{it.reason?'編集':'追記'}</b><small>任意</small></button></div><button class="quiet" onclick={()=>app.altering=false}>キャンセル</button></div>

<style common>
 .opts{display:grid;gap:8px}.opts button{text-align:left;border-radius:16px!important;padding:11px 15px!important;min-height:60px}.opts b,.opts small{display:block;line-height:1.5}.opts b{font-size:var(--size-body)}
 .opts small{font-weight:400;font-size:var(--size-small);color:var(--sub);display:block}
</style>
