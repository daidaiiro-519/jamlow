<script lang="ts">
 // Amounts of tokens beside each other, the longest across the whole width. `again` is the part that only read the same conversation again or, with `waste`, that was read for nothing.
 import {amount} from './usage'
 let {list,most}:{list:{name:string;n:number;again?:number;waste?:boolean;look?:'real'|'more'}[];most?:number}=$props()
 let top=$derived(most??Math.max(...list.map(r=>r.n)))
</script>
<dl>{#each list as r (r.name)}<dt>{r.name}</dt><dd><i class={r.look} class:again={r.again} class:waste={r.waste} style:width={`${Math.max(4,r.n/top*100)}%`} style:--again={`${Math.min(100,(r.again??0)/r.n*100)}%`}></i>{amount(r.n)}</dd>{/each}</dl>
<style>
 dl{display:grid;grid-template-columns:auto minmax(0,1fr);gap:8px 12px;margin:0 0 8px;font-size:var(--size-text);line-height:1.5}dt{font-weight:700}dd{margin:0;color:var(--sub);font-size:var(--size-small)}
 i{display:block;height:20px;margin:1px 0 2px;border-radius:10px;background:var(--mint-deep);overflow:hidden}.real{background:var(--main)}.more{background:var(--notice)}.again{background:linear-gradient(to right,var(--part,var(--mascot)) var(--again),var(--main) var(--again))}
 .waste{--part:var(--notice)}
</style>
