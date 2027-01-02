<script module lang="ts">
 // A wish is over when it is finished, needs nothing, or its item was withdrawn.
 export const wishOver=(w:{state:string})=>['完了','対応なし','取り下げ','取り込み済み','無効'].includes(w.state)
</script>
<script lang="ts">
 // One line per result, a picture and a short name. The person's own words wait behind the press.
 // Wishes that became the same item share a line, which leads straight to that item; its story there holds every word of them.
 import Ticket from './Ticket.svelte'
 import ItemTicket from './ItemTicket.svelte'
 import {named,reasonOf} from './doing'
 import {triage} from './act.svelte'
 import {app} from './state.svelte'
 import {saidOf,SHOWN,type Shaped} from './shape'
 type Row={w:Shaped;n:number}
 let {list,go,all=$bindable(false)}:{list:Shaped[];go:(id:string)=>void;all?:boolean}=$props()
 let shown=$state<string[]>([]), whole=$state<string[]>([]), original=$state<string[]>([])
 // What goes on with a wish that became no item yet.
 const why=(id:string)=>{const x=app.works.find(x=>x.id===id);return x&&reasonOf(x,app.clock)}
 const words=(w:Shaped)=>original.includes(w.id)?w.said:saidOf(w)
 const when=(t:number)=>new Date(t).toLocaleString('ja-JP',{month:'numeric',day:'numeric',hour:'2-digit',minute:'2-digit'})
 const rows=(ws:Shaped[])=>ws.reduce<Row[]>((a,w)=>{const same=w.items.length===1&&!w.name?a.find(r=>r.w.items.length===1&&!r.w.name&&r.w.items[0].id===w.items[0].id):undefined;if(same)same.n++;else a.push({w,n:1});return a},[])
 const stateIn=(id:string)=>{const i=app.v.list.find(x=>x.id===id);return i?named(i.is):'取り込み済み'}
 const wishes=(rs:Row[])=>rs.reduce((n,r)=>n+r.n,0)
 let done=$derived(rows(list.filter(w=>w.state==='完了'))), none=$derived(rows(list.filter(w=>w.state!=='完了'&&wishOver(w)))), open=$derived(rows(list.filter(w=>!wishOver(w))).sort((a,b)=>+b.w.yours-+a.w.yours))
</script>
{#snippet face({w,n}:Row,tell:boolean,open?:boolean,onclick?:()=>void)}<Ticket title={w.title} who={wishOver(w)?undefined:w.state===SHOWN?'live':'dig'} you={tell&&w.yours} over={w.state==='完了'||!wishOver(w)?'':w.state==='対応なし'?'無効':w.state} line={[w.issue&&'送信元：GitHub',w.target&&w.target!==w.title&&`対象：${w.target}`,tell&&why(w.id),n>1&&`要望${n}件`].filter(Boolean).join('　')} tag={tell?w.state:''} bad={tell&&w.yours} {open} {onclick}/>{/snippet}
{#snippet row(r:Row,tell:boolean)}{@const w=r.w}{#if w.items.length===1}{@render face(r,tell,undefined,()=>go(w.items[0].id))}{:else}{@const on=shown.includes(w.id)}<div class="wish">{@render face(r,tell,on,()=>shown=on?shown.filter(i=>i!==w.id):[...shown,w.id])}{#if on}<div class="op">
 <div class="said"><q class:whole={whole.includes(w.id)}>{words(w)}</q>{#if (words(w).length>60||words(w).split('\n').length>3)&&!whole.includes(w.id)}<button class="quiet" onclick={()=>whole=[...whole,w.id]}>全文を表示</button>{/if}<small>{when(w.at)}</small>{#if w.issue&&/^https:\/\/github\.com\//.test(w.issue.url)}<a href={w.issue.url} target="_blank" rel="noopener">GitHubで表示</a>{/if}</div>
 {#if w.issue?.ja}<button class="quiet org" onclick={()=>original=original.includes(w.id)?original.filter(i=>i!==w.id):[...original,w.id]}>{original.includes(w.id)?'日本語訳を表示':`原文${w.issue.lang?`（${w.issue.lang}）`:''}を表示`}</button>{/if}
 {#if w.state==='判断待ち'}<div class="act"><button class="go" data-hold={!!app.sending||undefined} onclick={e=>triage(w.id,'add',e)}>バックログに追加</button><button class="quiet" data-hold={!!app.sending||undefined} onclick={e=>triage(w.id,'decline',e)}>対応しない</button><small>押すと、判断の結果をGitHubで返信</small></div>{/if}
 {#if w.note&&w.name}<p>{w.note}</p>{/if}
 {#each w.items as i (i.id)}<div class="in"><ItemTicket id={i.id} title={i.title} state={stateIn(i.id)} onclick={()=>go(i.id)}/></div>{/each}
</div>{/if}</div>{/if}{/snippet}
{#if open.length}<h2>対応中<small>{wishes(open)}件</small></h2><div class="rows">{#each open as r (r.w.id)}{@render row(r,true)}{/each}</div>{/if}
{#if done.length}<h2>完了<small>{wishes(done)}件</small></h2><div class="rows">{#each all?done:done.slice(0,5) as r (r.w.id)}{@render row(r,false)}{/each}</div>
 {#if done.length>5}<button class="quiet all" onclick={()=>all=!all}>{all?'折りたたむ':`すべて表示（${wishes(done)}件）`}</button>{/if}{/if}
{#if none.length}<h2>対応なし<small>{wishes(none)}件</small></h2><div class="rows">{#each none as r (r.w.id)}{@render row(r,false)}{/each}</div>{/if}
<style common>
 h2{display:flex;align-items:baseline;gap:8px;font-size:var(--size-head);margin:24px 0 8px;color:var(--main)}h2 small{font-size:var(--size-small);font-weight:400;color:var(--sub)}
 .rows{display:grid;gap:8px}.op{margin:0 8px;padding:12px 0 14px;border:1.5px solid color-mix(in srgb,var(--wood) 32%,var(--cream));border-top:0;border-radius:0 0 14px 14px;background:var(--white)}.in{margin:10px 14px 0}small{font-size:var(--size-small);color:var(--sub)}
 .said{margin:0 14px;background:var(--cream);border-radius:4px 16px 16px 16px;padding:10px 14px}q{quotes:none;display:-webkit-box;-webkit-box-orient:vertical;-webkit-line-clamp:3;line-clamp:3;overflow:hidden;font-size:var(--size-text);line-height:1.6;overflow-wrap:anywhere;color:var(--ink)}q.whole{display:block;white-space:pre-wrap}.said button{display:block;margin:8px 0}.said small{display:block}.said a{display:inline-flex;align-items:center;min-height:44px;font-size:var(--size-small);color:var(--main)}
 p{margin:10px 14px 0;font-size:var(--size-text);line-height:1.55}
 .org{display:block;margin:10px 14px 0}.act{display:grid;gap:8px;margin:14px 14px 0;text-align:center}.act button{width:100%;text-align:center}
</style>
