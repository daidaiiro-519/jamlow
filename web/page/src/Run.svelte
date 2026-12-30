<script lang="ts">
 // What came of a check that was really run: what was done, what was expected and what happened, in this order for a screen, an API or a job alike.
 // The page itself compares the two, so a run is never shown as matching only because someone wrote that it did.
 import {matches,type Run} from './send'
 let {run}:{run:Run}=$props()
 let ok=$derived(matches(run)), wants=$derived(run.want.split('\n')), gots=$derived(run.got.split('\n'))
 const open=$derived(run.open&&/^https:\/\//.test(run.open.url)?run.open:undefined)
</script>
<div class="run">
 <small>{run.label}</small><p>{run.act}</p>
 <div class="pair"><div><small>期待する結果</small>{#each wants as l,i}<b class:diff={!ok&&l.trim()!==gots[i]?.trim()}>{l}</b>{/each}</div>
  <div class:ok class:ng={!ok}><small>実際の結果</small>{#each gots as l,i}<b class:diff={!ok&&l.trim()!==wants[i]?.trim()}>{l}</b>{/each}<em>{ok?'✓ 一致':'✕ 不一致'}</em></div></div>
 <small class="when">{new Date(run.at).toLocaleString('ja-JP',{month:'numeric',day:'numeric',hour:'2-digit',minute:'2-digit'})}・{run.by}</small>
 {#if open}<a href={open.url} target="_blank" rel="noopener">{open.name}</a>{/if}
</div>
<style>
 .run{margin:0 0 16px 37px;font-size:var(--size-text);line-height:1.55}small{display:block;font-size:var(--size-small);color:var(--sub)}p{margin:0 0 9px;overflow-wrap:anywhere}
 .pair{display:grid;grid-template-columns:1fr 1fr;gap:8px}.pair>div{border:1px solid var(--line);border-radius:13px;padding:8px 11px;min-width:0;background:var(--white)}b{display:block;overflow-wrap:anywhere}
 .pair .ok{background:var(--active);border-color:var(--main)}.pair .ng{background:var(--rose);border-color:var(--notice)}em{font-style:normal;font-weight:700;font-size:var(--size-small);color:var(--main)}.ng em{color:var(--notice-ink)}.diff{color:var(--notice-ink);text-decoration:underline;text-underline-offset:3px}
 .when{margin-top:8px}a{display:flex;align-items:center;justify-content:center;min-height:46px;margin-top:9px;border:1px solid var(--outline);border-radius:14px;color:var(--main);font-weight:700;text-decoration:none}a:focus-visible{outline:2px solid var(--focus);outline-offset:1px}
</style>
