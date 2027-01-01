<script lang="ts">
 // Every adoption, the newest first, day by day. One line each: the item, the adopted plan and what became of it.
 // Behind the press stand the plans that were not adopted, so that an earlier choice can be compared again.
 import ItemTicket from './ItemTicket.svelte'
 import type {Adoption} from './history'
 let {list,go,back=false,open=$bindable('')}:{list:Adoption[];go:(id:string)=>void;back?:boolean;open?:string}=$props()
 const day=(t:number)=>new Date(t).toLocaleDateString('ja-JP',{month:'long',day:'numeric'}), clock=(t:number)=>new Date(t).toLocaleTimeString('ja-JP',{hour:'2-digit',minute:'2-digit'})
 const after=(ms:number)=>{const m=Math.round(ms/60000);return m<60?`${Math.max(m,1)}分後`:m<2880?`${Math.round(m/60)}時間後`:`${Math.round(m/1440)}日後`}
 let returned=$derived(list.filter(a=>a.back.length)), shown=$derived(back?returned:list)
 let days=$derived(shown.reduce<{day:string;all:Adoption[]}[]>((d,a)=>{const n=day(a.at);if(d.at(-1)?.day===n)d.at(-1)!.all.push(a);else d.push({day:n,all:[a]});return d},[]))
</script>
{#each days as d (d.day)}<h2>{d.day}</h2><div class="line1">{#each d.all as a (a.key)}{@const on=open===a.key}<section class="ev" class:on>
 <ItemTicket id={a.id} title={a.title} state={['受け入れ','完了'].includes(a.end)?'完了':['別の案に変更','採用の取り消し'].includes(a.end)?'無効':a.end} line={a.plan.name} tag={a.back.length?`差し戻し ${a.back.length}回`:['受け入れ','完了'].includes(a.end)?'':a.end} bad={!!a.back.length} open={on} onclick={()=>open=on?'':a.key}/>
 {#if on}<div class="op"><div class="pl y"><small>採用した案</small><b>{a.plan.name}</b>{#if a.plan.out}<p>{a.plan.out}</p>{/if}</div>
  {#each a.others as o}<div class="pl"><small>採用しなかった案</small><b>{o.name}</b><p>{o.out}</p></div>{/each}
  <dl><dt>採用</dt><dd>{clock(a.at)}</dd>{#if a.reason}<dt>採用理由</dt><dd>{a.reason}</dd>{/if}{#each a.back as b}<dt>差し戻し</dt><dd class="told">{b.reason}</dd>{/each}<dt>結果</dt><dd>{a.end}{#if a.endAt}（採用の{after(a.endAt-a.at)}）{/if}</dd></dl>
  <button class="to" onclick={()=>go(a.id)}>アイテムの画面を表示</button></div>{/if}</section>{/each}</div>
{:else}<p class="none">{back?'差し戻しがあった採用はありません。':'採用した案はありません。'}</p>{/each}
<style>
 h2{font-size:var(--size-head);margin:22px 0 8px;color:var(--main)}
 .line1{display:grid;gap:8px}.ev{min-width:0}small{font-size:var(--size-small);font-weight:400;color:var(--sub)}
 .op{margin:0 8px;padding:2px 12px 12px;border:1.5px solid color-mix(in srgb,var(--wood) 32%,var(--cream));border-top:0;border-radius:0 0 14px 14px;background:var(--white)}.pl{border-radius:12px;padding:8px 12px 10px;margin-top:8px;background:var(--paper)}.pl.y{background:var(--active);border:2px solid var(--main)}.pl small{display:block}.pl.y small{color:var(--main);font-weight:700}.pl b{font-size:var(--size-body);color:var(--ink)!important}.pl p{margin:2px 0 0;font-size:var(--size-text);line-height:1.5}
 dl{display:grid;grid-template-columns:auto 1fr;gap:5px 14px;margin:12px 2px 0;font-size:var(--size-text);line-height:1.55}dt{color:var(--sub)}dd{margin:0}.told{white-space:pre-line;overflow-wrap:anywhere;display:-webkit-box;-webkit-box-orient:vertical;-webkit-line-clamp:3;line-clamp:3;overflow:hidden}
 .to{width:100%;min-height:46px;margin-top:12px;border:2px solid var(--main)!important;border-radius:23px!important;font-size:var(--size-body)!important;color:var(--main)!important}.none{margin:18px 2px;color:var(--sub)}
</style>
