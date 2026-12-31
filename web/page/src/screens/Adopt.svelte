<script lang="ts">
 import Why from '../Why.svelte'
 import Unkept from '../Unkept.svelte'
 import Art from '../Art.svelte'
 import {goes,app} from '../state.svelte'
 import {decide,stay,redo,reopen,refuse} from '../act.svelte'
 let {it,w}:{it:NonNullable<typeof app.it>;w:NonNullable<typeof app.w>}=$props()
 const a=$derived(app.v.answerOf(app.open,app.asking)),act=$derived(app.asking==='new'?'新しい案を依頼':app.asking==='back'?'差し戻し':app.asking==='open'?'採用待ちに戻す':app.review?'採用する案の変更':'案の採用')
</script>
 <!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_static_element_interactions -->
 <div class="veil" onclick={()=>{if(!app.sending&&!app.halfway)app.asking=''}}></div>
 <div class="sheet" role="dialog" aria-modal="true" aria-label={act} tabindex="-1" bind:this={app.sheet}><h2>{app.clash.length?'過去の採用と矛盾しています':act}</h2>
  <p>{#if a&&!app.clash.length}<b>{a.name}</b>{/if}<small>{app.asking==='back'?'「実装中」に戻り、Claudeが修正します。':app.asking==='new'?'新しい案ができるまで、採用中の案は変わりません。':app.asking==='open'?'「採用待ち」に戻ります。':app.clash.length?'有効にする採用を指定してください。もう一方は履歴に残り、元に戻せます。':`採用すると「${goes(app.open,a)}」になります。`}{#if app.review&&app.asking!=='back'}<br/>これまでに採用した案は、履歴に残ります。{/if}</small></p>
  {#if app.folds.length&&a&&!app.review}<p class="advice"><b>重複する採用待ち{app.folds.length}件を整理</b><small>{app.folds.map(e=>e.title).join('、')}</small></p>{/if}
  {#if app.clash.length}<div class="list clash">{#each [{t:'新しい案',i:it},...app.clash.map(o=>({t:'過去の採用',i:o!}))] as c}<div class="ended"><Art kind={c.i.art}/><span><small>{c.t}：{c.i.id===app.open?a!.name:c.i.a!.name}</small><b>{c.i.title}</b></span></div>{/each}</div>{/if}
  {#if app.asking==='new'||app.asking==='back'}<Why bind:text={app.why} label="フィードバック" hint={app.asking==='back'?'満たしていない受け入れ条件や、気になる点':'新しい案の作成に使用します'} place="フィードバックを入力"/>
  {/if}
  {#if app.problem}<p class="problem" role="alert">{app.problem}</p>{/if}
  {#if app.stuck}<Unkept inside={()=>app.asking=''}/>{/if}{#if app.stuck&&app.stuck.stage!=='back'}{:else if app.clash.length}<div class="pickone"><button class="go" data-hold={!!app.sending||undefined} onclick={e=>decide(app.asking,e)}>新しい案を有効にする</button><button class="re" data-hold={!!app.sending||undefined} onclick={stay}>過去の採用を維持する</button><button class="quiet" data-hold={!!app.sending||undefined} onclick={()=>app.asking=''}>キャンセル</button></div>{:else}<div class="two"><button class="re" data-hold={!!app.sending||undefined} onclick={()=>app.asking=''}>キャンセル</button><button class="go" data-hold={!!app.sending||undefined} disabled={((app.asking==='new'||app.asking==='back')&&!app.why.trim())} onclick={e=>app.asking==='back'?refuse(e):app.asking==='new'?redo(e):app.asking==='open'?reopen(e):decide(app.asking,e)}>{app.asking==='back'?'差し戻す':app.asking==='new'?'依頼する':app.asking==='open'?act:app.review?'採用する案を変更する':'採用する'}</button></div>{/if}</div>

<style common>
 .clash{margin:12px 0}.clash .ended{padding:11px 13px}.clash :global(svg){width:38px;height:38px;flex:none}.pickone{display:grid;gap:8px;margin-top:12px}.pickone button{width:100%;margin:0}
 .pickone .quiet{justify-self:center;width:auto}
</style>
