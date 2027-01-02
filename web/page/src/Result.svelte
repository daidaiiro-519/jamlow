<script lang="ts">
 // What a check without a screen came to: what was really seen, the result itself, and what has not been checked.
 import Run from './Run.svelte'
 import Untold from './Untold.svelte'
 import View,{pin} from './View.svelte'
 import {matches,type Run as RunOf} from './send'
 let {run,how='',see='',framed=false,shots}:{run?:RunOf;how?:string;see?:string;framed?:boolean;shots?:{[name:string]:string}}=$props()
 let ok=$derived(run?matches(run):!!how), got=$derived(run?run.got.split('\n'):[how]), open=$derived(run?.open&&/^https:\/\//.test(run.open.url)?run.open:undefined)
 let copied=$state('')
 async function copy(){try{await navigator.clipboard.writeText(run!.ask!);copied='コピー済み'}catch{copied='コピーできませんでした。次の文をチャットに入力してください'}}
</script>
<div class="result" class:framed>
 {#if run?.view}<View v={run.view} {shots} pins={run.points}/>{/if}
 {#if run?.blind}<Untold list={[run.blind]}/>{/if}
 {#if !run&&!how}<p class="rest"><b>未検証</b>この条件は、まだ検証していません</p>
 {:else if ok&&run?.rows}<table><thead><tr><th>内容</th><th>表示</th><th>調査結果</th></tr></thead><tbody>{#each run.rows as r}<tr><th>{r.name}</th><td>{r.shown}</td><td class:ng={r.shown!==r.real}>{r.real} {r.shown===r.real?'✓':'✕'}</td></tr>{/each}</tbody></table>
 {:else if ok&&run?.points}<ol class="seen" aria-label="絵で確認できること">{#each run.points as p,i}<li><u aria-hidden="true">{pin(i)}</u><span>{p.text}</span></li>{/each}</ol>
 {:else if ok&&run&&run.got===see}<p class="same"><svg viewBox="0 0 26 26" aria-hidden="true"><circle cx="13" cy="13" r="12"/><path d="M7.500 13.500l4 4 7.500-9"/></svg>期待する結果と一致</p>
 {:else if ok}<div class="got"><small>{run?.from??'実際の結果'}</small>{#each got as l,i}<span class:first={!i}>{l}</span>{/each}</div>
 {:else}<Run run={run!}/>{/if}
 {#if run?.rest}<p class="rest"><b>未検証</b>{run.rest}</p>{/if}
 {#if run?.ask}<button onclick={copy}>{copied==='コピー済み'?copied:'自分で試す'}：「{run.ask}」</button>{#if copied&&copied!=='コピー済み'}<p class="note" role="status">{copied}</p>{/if}{/if}
 {#if ok&&open}<a href={open.url} target="_blank" rel="noopener">{open.name}</a>{/if}
 {#if run&&ok&&!framed}<details class="how"><summary>検証方法<small>{new Date(run.at).toLocaleString('ja-JP',{month:'numeric',day:'numeric',hour:'2-digit',minute:'2-digit'})}</small></summary><dl><dt>操作</dt><dd>{run.act}</dd><dt>環境</dt><dd>{run.by}</dd></dl></details>{/if}
</div>
<style>
 .seen{list-style:none;margin:0;padding:12px 13px 13px;display:grid;gap:9px;border-radius:16px;background:var(--active)}.seen::before{content:'絵で確認できること';font-size:var(--size-small);font-weight:700;color:var(--main)}.seen li{display:grid;grid-template-columns:26px 1fr;gap:10px;align-items:start;font-size:var(--size-body);line-height:1.6;color:var(--ink)}.seen span{word-break:auto-phrase;overflow-wrap:anywhere}
 u{margin:0!important;width:26px;height:26px;border-radius:50%;display:grid;place-items:center;background:var(--main);color:var(--white);font:700 var(--size-text)/1 sans-serif;text-decoration:none}.same{display:flex;align-items:center;gap:9px;padding:9px 13px;border-radius:16px;background:var(--active);font-size:var(--size-body);font-weight:700;color:var(--main)}.same svg{width:24px;flex:none}.same circle{fill:var(--main)}.same path{fill:none;stroke:var(--white);stroke-width:3;stroke-linecap:round;stroke-linejoin:round}
 .result{display:grid;gap:8px;margin:0 0 14px}.framed{margin:24px 0 4px;scroll-margin-top:126px}
 .got{border:2px solid var(--main);border-radius:16px;padding:8px 13px;background:var(--active)}.got small{display:block;font-size:var(--size-small);font-weight:700;color:var(--main)}.got span{display:block;font-size:var(--size-text);line-height:1.55;overflow-wrap:anywhere}.got .first{font-size:var(--size-head);font-weight:700}
 table{width:100%;border-collapse:collapse;border:2px solid var(--main);border-radius:16px;font-size:var(--size-text);border-spacing:0}thead th{font-size:var(--size-small);color:var(--main);background:var(--active)}th,td{padding:6px 11px;text-align:left}tbody tr{border-top:1px solid var(--line)}tbody th{font-weight:400}td{font-weight:700;white-space:nowrap}.ng{color:var(--notice-ink)}
 .how summary{display:flex;align-items:center;gap:10px;min-height:44px;font-size:var(--size-text);color:var(--main);cursor:pointer}.how small{font-weight:400;color:var(--sub)}dl{display:grid;grid-template-columns:auto 1fr;gap:4px 12px;margin:0 0 8px;font-size:var(--size-text);line-height:1.55}dt{color:var(--sub)}dd{margin:0}
 p{margin:0}.rest{border-radius:14px;padding:8px 13px;background:var(--rose);font-size:var(--size-text);line-height:1.55;color:var(--ink)}.rest b{color:var(--notice-ink);margin-right:10px}.note{font-size:var(--size-small);line-height:1.55;color:var(--sub)}
 button,a{display:flex;align-items:center;justify-content:center;width:100%;min-height:46px;border:1px solid var(--outline);border-radius:14px;background:var(--white);color:var(--main);font-size:var(--size-text);font-weight:700;text-decoration:none;box-sizing:border-box}a:focus-visible{outline:2px solid var(--focus);outline-offset:1px}.result :global(.run){margin:0}
</style>
