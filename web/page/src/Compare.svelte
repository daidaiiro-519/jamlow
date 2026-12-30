<script lang="ts">
 // Plans side by side, one point at a time. A cell starts with + (an advantage) or - (a drawback); without a mark it is neither.
 let {table,pick=-1}:{table:{head:string[];rows:string[][]};pick?:number}=$props()
</script>
{#snippet cell(t:string)}{@const m=t[0]==='+'?'good':t[0]==='-'?'weak':''}<span class={m}>{#if m}<svg viewBox="0 0 20 20" role="img" aria-label={m==='good'?'メリット':'デメリット'}>{#if m==='good'}<circle cx="10" cy="10" r="9.500" fill="var(--main)"/><path d="M5.500 10.300l3 3 6-6.300" fill="none" stroke="var(--white)" stroke-width="2.300" stroke-linecap="round" stroke-linejoin="round"/>{:else}<path d="M10 1.800 19 18H1Z" fill="var(--notice)" stroke="var(--notice)" stroke-width="1.600" stroke-linejoin="round"/><path d="M10 7.500v5M10 15.200h.01" stroke="var(--white)" stroke-width="2.200" stroke-linecap="round"/>{/if}</svg>{/if}<b>{m?t.slice(1):t}</b></span>{/snippet}
<details class="compare"><summary>案の比較表</summary><div class="cols" class:many={table.head.length>2} style={`--n:${table.head.length}`} role="table" aria-label="案の比較表">
 <div class="row top" role="row">{#each table.head as h,i}<div role="columnheader" class:pick={i===pick}>{#if i===pick}<i class="rec">推奨</i>{/if}{h}</div>{/each}</div>
 {#each table.rows as r}<div class="row" role="row"><small role="rowheader">{r[0]}</small>{#each r.slice(1) as t,i}<div role="cell" class:pick={i===pick}>{@render cell(t)}</div>{/each}</div>{/each}</div></details>
<style>
 .compare{border-top:1px solid var(--line)}summary{padding:12px 14px;font-size:var(--size-body)}.cols{padding:0 12px 14px}
 .row{display:grid;grid-template-columns:repeat(var(--n),1fr);column-gap:8px}.row>small{grid-column:1/-1;padding:12px 2px 5px;font-size:var(--size-small);color:var(--sub)}
 .row>div{border-radius:12px;background:var(--paper);padding:10px 11px;min-width:0}.row>.pick{background:var(--active)}
 .top>div{display:flex;flex-direction:column;justify-content:flex-end;align-items:center;text-align:center;font-weight:700;font-size:var(--size-body);line-height:1.35;color:var(--ink)}
 span{display:flex;gap:7px;align-items:flex-start}svg{width:19px;flex:none;margin-top:1px}b{font-size:var(--size-text);line-height:1.45;min-width:0}
 .many .row{column-gap:6px}.many .row>div{padding:9px 7px}.many span{flex-direction:column;gap:3px}.many b{font-size:var(--size-small)}.many .top>div{font-size:var(--size-small)}
</style>
