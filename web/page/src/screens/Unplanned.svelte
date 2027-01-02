<script lang="ts">
 import DoingView from '../Doing.svelte'
 import Waiting from '../Waiting.svelte'
 import {named,reasonOf} from '../doing'
 import Dino from '../Dino.svelte'
 import ItemStory from '../ItemStory.svelte'
 import Bar from '../Bar.svelte'
 import {label,backTo,app} from '../state.svelte'
 import {goBack} from '../go.svelte'
 import {first} from '../act.svelte'
 let {it}:{it:NonNullable<typeof app.it>}=$props()
</script>
 <Bar to={app.fromMix?'まとめた案':backTo(app.fromList)} back={goBack}/>
 <h1>{it.title}</h1><p class="trouble">{it.e!.trouble}</p>
 {#if app.work?.steps&&app.work.act!=='you'}<div class="now2"><DoingView w={app.work} now={app.clock}/></div>{:else if app.work?.act!=='you'}<div class="work"><Dino s={0}/><p>{named(it.is)}<small>{reasonOf(it.is,app.clock)}</small><small>{label(it)}</small></p></div>{/if}<Waiting {it}/>
 {#if app.ready&&!app.work?.steps&&!it.e!.fix&&!it.e!.want}<button class="wide" data-hold={!!app.sending||undefined} onclick={first}>このアイテムの案を優先して作成するよう依頼</button>{/if}
 <details class="src" open><summary>これまでの流れ</summary><ItemStory/><section class="whybox"><b>優先順位の理由</b><p>{it.rank}</p></section></details>{#if app.problem}<p class="problem" role="alert">{app.problem}</p>{/if}

<style common>
 .src{margin-top:16px;border-top:1px solid var(--line);padding-top:12px}.src summary{min-height:32px}.whybox{margin-top:20px;display:grid;gap:8px}.whybox p{margin:0}
</style>
