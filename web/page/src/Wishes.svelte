<script module lang="ts">
 // A wish is over when it is finished, needs nothing, or its item was withdrawn.
 export const wishOver=(w:{state:string})=>['完了','対応なし','取り下げ','取り込み済み','無効'].includes(w.state)
</script>
<script lang="ts">
 // One line per result, a picture and a short name. The person's own words wait behind the press.
 // Wishes that became the same item share a line, which leads straight to that item; its story there holds every word of them.
 import Art from './Art.svelte'
 import {yoursToMove} from './statuses'
 import {triage} from './act.svelte'
 import {app} from './state.svelte'
 import {saidOf,type Shaped} from './shape'
 type Row={w:Shaped;n:number}
 let {doing={},list,go,all=$bindable(false)}:{doing?:{[id:string]:string};list:Shaped[];go:(id:string)=>void;all?:boolean}=$props()
 let whole=$state<string[]>([]), original=$state<string[]>([])
 const words=(w:Shaped)=>original.includes(w.id)?w.said:saidOf(w)
 const when=(t:number)=>new Date(t).toLocaleString('ja-JP',{month:'numeric',day:'numeric',hour:'2-digit',minute:'2-digit'})
 const rows=(ws:Shaped[])=>ws.reduce<Row[]>((a,w)=>{const same=w.items.length===1&&!w.name?a.find(r=>r.w.items.length===1&&!r.w.name&&r.w.items[0].id===w.items[0].id):undefined;if(same)same.n++;else a.push({w,n:1});return a},[])
 const wishes=(rs:Row[])=>rs.reduce((n,r)=>n+r.n,0)
 let done=$derived(rows(list.filter(w=>w.state==='完了'))), none=$derived(rows(list.filter(w=>w.state!=='完了'&&wishOver(w)))), open=$derived(rows(list.filter(w=>!wishOver(w))).sort((a,b)=>+yoursToMove(b.w.state)-+yoursToMove(a.w.state)))
</script>
{#snippet face({w,n}:Row,tell:boolean)}<Art kind={w.art??w.items[0]?.art??7}/><b>{w.title}{#if w.issue}<small class="for">送信元：GitHub</small>{/if}{#if w.target&&w.target!==w.title}<small class="for">対象：{w.target}</small>{/if}{#if tell&&doing[w.id]}<small class="for">{doing[w.id]}</small>{/if}</b>{#if n>1}<small>要望{n}件</small>{/if}{#if tell}<em class:you={yoursToMove(w.state)}>{w.state}</em>{/if}{/snippet}
{#snippet row(r:Row,tell:boolean)}{@const w=r.w}{#if w.items.length===1}<button class="to" onclick={()=>go(w.items[0].id)}>{@render face(r,tell)}</button>{:else}<details>
 <summary>{@render face(r,tell)}</summary>
 <div class="said"><q class:whole={whole.includes(w.id)}>{words(w)}</q>{#if (words(w).length>60||words(w).split('\n').length>3)&&!whole.includes(w.id)}<button class="quiet" onclick={()=>whole=[...whole,w.id]}>全文を表示</button>{/if}<small>{when(w.at)}</small>{#if w.issue&&/^https:\/\/github\.com\//.test(w.issue.url)}<a href={w.issue.url} target="_blank" rel="noopener">GitHubで表示</a>{/if}</div>
 {#if w.issue?.ja}<button class="quiet org" onclick={()=>original=original.includes(w.id)?original.filter(i=>i!==w.id):[...original,w.id]}>{original.includes(w.id)?'日本語訳を表示':`原文${w.issue.lang?`（${w.issue.lang}）`:''}を表示`}</button>{/if}
 {#if w.state==='判断待ち'}<div class="act"><button class="go" data-hold={!!app.sending||undefined} onclick={e=>triage(w.id,'add',e)}>バックログに追加</button><button class="quiet" data-hold={!!app.sending||undefined} onclick={e=>triage(w.id,'decline',e)}>対応しない</button><small>押すと、判断の結果をGitHubで返信</small></div>{/if}
 {#if w.note&&w.name}<p>{w.note}</p>{/if}
 {#each w.items as i (i.id)}<button class="item" onclick={()=>go(i.id)}><Art kind={i.art}/><span>{i.title}</span></button>{/each}
</details>{/if}{/snippet}
{#if open.length}<h2>対応中<small>{wishes(open)}件</small></h2><div class="rows">{#each open as r (r.w.id)}{@render row(r,true)}{/each}</div>{/if}
{#if done.length}<h2>完了<small>{wishes(done)}件</small></h2><div class="rows">{#each all?done:done.slice(0,5) as r (r.w.id)}{@render row(r,false)}{/each}</div>
 {#if done.length>5}<button class="quiet all" onclick={()=>all=!all}>{all?'折りたたむ':`すべて表示（${wishes(done)}件）`}</button>{/if}{/if}
{#if none.length}<h2>対応なし<small>{wishes(none)}件</small></h2><div class="rows">{#each none as r (r.w.id)}{@render row(r,false)}{/each}</div>{/if}
<style common>
 h2{display:flex;align-items:baseline;gap:8px;font-size:var(--size-head);margin:24px 0 8px;color:var(--main)}h2 small{font-size:var(--size-small);font-weight:400;color:var(--sub)}
 .rows{border:1px solid var(--line);border-radius:18px;overflow:hidden;background:var(--white)}.rows>*+*,.rows>.to+*,.rows>*+.to{border-top:1px solid var(--line)!important}details[open]{padding-bottom:14px}
 summary,.to{display:flex;align-items:center;gap:10px;position:relative;box-sizing:border-box;width:100%;min-height:60px;padding:8px 40px 8px 12px!important;text-align:left;border:0!important;border-radius:0!important;background:none!important;color:var(--ink);font-weight:400;cursor:pointer;list-style:none}summary::-webkit-details-marker{display:none}.to:active{background:var(--paper)!important}
 summary:after,.to:after{content:'';position:absolute;right:19px;top:calc(50% - 6px);width:8px;height:8px;margin:0!important;border:solid var(--main);border-width:0 1.5px 1.5px 0;transform:rotate(45deg)}details[open] summary:after{transform:rotate(225deg);top:calc(50% - 1px)}.to:after{transform:rotate(-45deg);top:calc(50% - 4px)}
 .rows :global(svg){width:42px;flex:none}b{flex:1;min-width:0;font-size:var(--size-body);line-height:1.45;color:var(--ink)!important;text-wrap:pretty}
 em{flex:none;font:700 var(--size-note)/1.6 sans-serif;border-radius:10px;padding:2px 9px;background:var(--canvas);color:var(--ink)}em.you{background:var(--notice);color:var(--white)}small{font-size:var(--size-small);color:var(--sub)}summary small,.to small{flex:none}
 b .for{display:block;font-weight:400}.said{margin:0 14px;background:var(--cream);border-radius:4px 16px 16px 16px;padding:10px 14px}q{quotes:none;display:-webkit-box;-webkit-box-orient:vertical;-webkit-line-clamp:3;line-clamp:3;overflow:hidden;font-size:var(--size-text);line-height:1.6;overflow-wrap:anywhere;color:var(--ink)}q.whole{display:block;white-space:pre-wrap}.said button{display:block;margin:8px 0}.said small{display:block}.said a{display:inline-flex;align-items:center;min-height:44px;font-size:var(--size-small);color:var(--main)}
 p{margin:10px 14px 0;font-size:var(--size-text);line-height:1.55}
 .org{display:block;margin:10px 14px 0}.act{display:grid;gap:8px;margin:14px 14px 0;text-align:center}.act button{width:100%;text-align:center}
 .item{display:flex;align-items:center;gap:10px;width:calc(100% - 28px);margin:8px 14px 0;text-align:left;min-height:50px;padding:6px 12px 6px 7px!important;border-radius:14px!important;background:var(--white);color:var(--main)}.item span{flex:1;min-width:0;font-size:var(--size-text)}
</style>
