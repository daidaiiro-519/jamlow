<script lang="ts">
 // What it is for, what comes first when two things conflict, and what must not happen.
 import type {Says} from './principles'
 let {points}:{points?:Says}=$props()
 let rows=$derived(points?([['aim','実現したいこと',points.aim],['first','大事にすること',points.first],['never','してはいけないこと',points.never]] as const).filter(r=>r[2]):[])
</script>
{#if rows.length}<dl>{#each rows as [k,name,t]}<div class={k}><dt><svg viewBox="0 0 28 28" aria-hidden="true"><circle cx="14" cy="14" r="14"/><path d={k==='aim'?'M10 22V7h10l-3 4 3 4H10':k==='first'?'M14 21l-6-6a4 4 0 0 1 6-5 4 4 0 0 1 6 5z':'M9 9l10 10M19 9L9 19'}/></svg>{name}</dt><dd>{t}</dd></div>{/each}</dl>{/if}
<style>
 dl{display:grid;gap:10px;margin:12px 0 0;padding-top:12px;border-top:1px solid var(--line)}dl div{display:grid;grid-template-columns:28px 1fr;column-gap:10px}dt{display:contents;font-size:var(--size-small);font-weight:700;color:var(--sub)}dt svg{grid-row:1/3;width:28px;height:28px}dt circle{fill:var(--main)}.aim circle{fill:var(--mascot-orange)}.never circle{fill:var(--cloth)}dt path{fill:none;stroke:var(--white);stroke-width:2.4;stroke-linecap:round;stroke-linejoin:round}dd{margin:0;font-size:var(--size-body);line-height:1.55;grid-column:2;word-break:auto-phrase}
</style>
