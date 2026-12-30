<script lang="ts">
 // What changed in each version of the plugin, the newest first. The ones after the version in use stand first, and the person decides here whether to update.
 import Bar from '../Bar.svelte'
 import Top from '../Top.svelte'
 import Art from '../Art.svelte'
 import Dino from '../Dino.svelte'
 import {closeSide} from '../go.svelte'
 import {renew} from '../act.svelte'
 import {app,clockOf} from '../state.svelte'
 import {changes,later,used} from '../commit'
 const day=(t:number)=>new Date(t).toLocaleDateString('ja-JP',{month:'long',day:'numeric'})
 // The newer versions come from the database; this page holds what led up to its own.
 let news=$derived(app.newer?.list.filter(v=>later(v.version,used))??[])
</script>
 <Bar to="前の画面" back={closeSide}/>
 <Top title="Jamlowの変更履歴" sub={`使用中のバージョン ${used}`} long/>
 {#if app.newer}{#if app.newer.asked}<div class="work now"><Dino s={2}/><p>更新中<small>{app.newer.version}への更新をClaudeに依頼：{clockOf(app.newer.asked)}</small></p></div>
 {:else if app.ready}<div class="now"><button class="go big" data-hold={!!app.sending||undefined} onclick={renew}>{app.newer.version}に更新する</button></div>
 {:else}<p class="now">Claudeとの会話で「Jamlowを{app.newer.version}に更新して」と送信してください。</p>{/if}{#if app.problem}<p class="problem" role="alert">{app.problem}</p>{/if}{/if}
 {#each [...news,...changes.filter(v=>!later(v.version,used))] as v (v.version)}{@const on=v.version===used}<h2>{v.version}<small>{day(v.at)}</small>{#if on||later(v.version,used)}<em class:on>{on?'使用中':'未更新'}</em>{/if}</h2>
 <div class="line1">{#each v.list as c}<div class="ev"><Art kind={c.art}/><b>{c.text}</b><i>{c.kind}</i></div>{/each}</div>{/each}
<style common>
 .now{margin-top:14px}.now button{width:100%}
 h2{display:flex;align-items:center;gap:8px;font-size:var(--size-head);margin:20px 0 8px;color:var(--main)}h2 small{font-size:var(--size-small);font-weight:400;color:var(--sub)}
 h2 em{margin-left:auto;font:700 var(--size-note)/1.6 sans-serif;border-radius:10px;padding:2px 9px;background:var(--rose);color:var(--notice-ink)}h2 em.on{background:var(--mint);color:var(--main)}
 .line1{display:grid;gap:8px;margin-left:6px;padding-left:12px;border-left:3px solid var(--mint-deep)}
 .ev{display:flex;align-items:center;gap:10px;min-height:58px;padding:7px 11px;border:1px solid var(--line);border-radius:16px;background:var(--white)}.ev :global(svg){width:40px;flex:none}
 b{flex:1;min-width:0;font-size:var(--size-body);line-height:1.45;color:var(--ink);text-wrap:pretty}.ev i{flex:none;font:400 var(--size-small)/1.6 sans-serif;color:var(--sub)}
</style>
