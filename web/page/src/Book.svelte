<script lang="ts">
 import StatusIcon from './StatusIcon.svelte'
 import {openSide} from './go.svelte'
 import {app} from './state.svelte'
</script>
{#if app.open!=='history'}<button class="book hist1" onclick={()=>openSide('history')}><StatusIcon name="履歴"/>履歴</button>{/if}{#if (app.structure||app.product)&&app.open!=='structure'}<button class="book map1" onclick={()=>openSide('structure')}><svg viewBox="0 0 24 24" aria-hidden="true"><path d="M9 3h6v5H9zM3 16h6v5H3zM15 16h6v5h-6zM12 8v4M6 16v-4h12v4" fill="none" stroke="currentColor" stroke-width="2.200" stroke-linejoin="round"/></svg>構成</button>{/if}<button class="book" aria-haspopup="dialog" onclick={()=>app.reading=true}><svg viewBox="0 0 24 24" aria-hidden="true"><path d="M12 6Q8 3.500 3 4.500V18.500Q8 17.500 12 20Q16 17.500 21 18.500V4.500Q16 3.500 12 6V20" fill="none" stroke="currentColor" stroke-width="2.200" stroke-linejoin="round"/></svg>原則</button>

<style common>
 .hist1 :global(svg){width:20px;height:20px;margin:0}.book{display:flex;align-items:center;gap:5px;border:0!important;background:none;color:var(--main)!important;min-height:44px;padding:0!important;white-space:nowrap}
 .book svg{width:20px;flex:none}
</style>
