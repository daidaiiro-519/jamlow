<script lang="ts">
 import Wishes from '../Wishes.svelte'
 import HistoryView from '../History.svelte'
 import Seg from '../Seg.svelte'
 import ItemTicket from '../ItemTicket.svelte'
 import Dino from '../Dino.svelte'
 import Undo from '../Undo.svelte'
 import Bar from '../Bar.svelte'
 import Top from '../Top.svelte'
 import {openFrom,closeSide} from '../go.svelte'
 import {app,PAST} from '../state.svelte'
</script>
 <Bar to={`${app.sides.at(-1)?.open?'前の画面':'ホーム'}`} back={closeSide}/>
 <Top title="履歴" sub={`${app.pastNow} ${app.pastN}件`}/>
 <div class="kindsof"><Seg items={PAST.map(p=>p.replace('・','・\u200b'))} at={PAST.indexOf(app.pastNow)} turn={i=>{app.pastAt={...app.pastAt,[app.kind]:PAST[i]};app.pastOpen=''}} label="履歴の種類"/></div>
 {#if app.pastNow==='要望'&&app.overWishes.length}<Wishes list={app.overWishes} go={openFrom} bind:all={app.allWishes}/>
 {:else if app.pastNow==='統合・取り下げ'&&app.v.over.length}<div class="pastlist history">{#each app.v.over as i (i.id)}<div class="ended"><ItemTicket id={i.id} title={i.title} state={app.v.endOf(i).short.startsWith('取り下げ')?'取り下げ':'取り込み済み'} line={app.v.endOf(i).short} onclick={()=>openFrom(i.id)}/><Undo id={i.id} title={i.title}/></div>{/each}</div>
 {:else if ['採用','差し戻し'].includes(app.pastNow)&&app.pastN}{#key app.pastNow}<HistoryView list={app.hist} go={openFrom} back={app.pastNow==='差し戻し'} bind:open={app.pastOpen}/>{/key}
 {:else}<div class="work none"><Dino s={0}/><p>{app.pastNow}の履歴はありません</p></div>{/if}

<style common>
 .pastlist{display:grid;gap:8px}.ended{padding:0!important;border:0!important}.ended>:global(.ticket){flex:1;min-width:0}.ended :global(.undo){flex:none}
 .kindsof :global(button){word-break:keep-all}
 .kindsof,.pastlist{margin-top:14px}
</style>
