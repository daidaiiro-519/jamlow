<script lang="ts">
 // What a part does together with others: the other one as its card, and one short line.
 import type {Row} from './structure'
 let {list,title}:{list:Row[];title:string}=$props()
</script>
{#if list.length}<div class="with"><h4>{title}</h4>{#each list as r}<p><b>{r.name}</b><span>{r.note}</span></p>{/each}</div>{/if}
<style>.with{scroll-margin-top:66px}h4{margin:12px 0 5px;font-size:var(--size-small);color:var(--main)}p{display:grid;grid-template-columns:118px 1fr;align-items:center;gap:11px;margin:0 0 6px;font-size:var(--size-text);line-height:1.45;color:var(--ink)}b{box-sizing:border-box;padding:5px 4px;border:2px solid var(--mascot);border-radius:11px;background:var(--white);text-align:center;font-size:var(--size-small);line-height:1.35;color:var(--ink)!important;word-break:auto-phrase;overflow-wrap:anywhere}</style>
