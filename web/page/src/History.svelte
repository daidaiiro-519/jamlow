<script lang="ts">
 // Every adoption, the newest first, day by day. One line each: the item, the adopted plan and what became of it.
 // Behind the press stand the plans that were not adopted, so that an earlier choice can be compared again.
 import Art from './Art.svelte'
 import type {Adoption} from './history'
 let {list,go,back=false,open=$bindable('')}:{list:Adoption[];go:(id:string)=>void;back?:boolean;open?:string}=$props()
 const day=(t:number)=>new Date(t).toLocaleDateString('ja-JP',{month:'long',day:'numeric'}), clock=(t:number)=>new Date(t).toLocaleTimeString('ja-JP',{hour:'2-digit',minute:'2-digit'})
 const after=(ms:number)=>{const m=Math.round(ms/60000);return m<60?`${Math.max(m,1)}分後`:m<2880?`${Math.round(m/60)}時間後`:`${Math.round(m/1440)}日後`}
 let returned=$derived(list.filter(a=>a.back.length)), shown=$derived(back?returned:list)
 let days=$derived(shown.reduce<{day:string;all:Adoption[]}[]>((d,a)=>{const n=day(a.at);if(d.at(-1)?.day===n)d.at(-1)!.all.push(a);else d.push({day:n,all:[a]});return d},[]))
</script>
{#each days as d (d.day)}<h2>{d.day}</h2><div class="line1">{#each d.all as a (a.key)}{@const on=open===a.key}<section class="ev" class:on>
 <button class="ro" aria-expanded={on} onclick={()=>open=on?'':a.key}><Art kind={a.art}/><span><b>{a.title}</b><small>{a.plan.name}</small></span><em class:bad={a.back.length} class:plain={!['受け入れ','完了'].includes(a.end)}>{a.back.length?`差し戻し ${a.back.length}回`:a.end}</em></button>
 {#if on}<div class="op"><div class="pl y"><small>採用した案</small><b>{a.plan.name}</b>{#if a.plan.out}<p>{a.plan.out}</p>{/if}</div>
  {#each a.others as o}<div class="pl"><small>採用しなかった案</small><b>{o.name}</b><p>{o.out}</p></div>{/each}
  <dl><dt>採用</dt><dd>{clock(a.at)}</dd>{#if a.reason}<dt>採用理由</dt><dd>{a.reason}</dd>{/if}{#each a.back as b}<dt>差し戻し</dt><dd class="told">{b.reason}</dd>{/each}<dt>結果</dt><dd>{a.end}{#if a.endAt}（採用の{after(a.endAt-a.at)}）{/if}</dd></dl>
  <button class="to" onclick={()=>go(a.id)}>アイテムの画面を表示</button></div>{/if}</section>{/each}</div>
{:else}<p class="none">{back?'差し戻しがあった採用はありません。':'採用した案はありません。'}</p>{/each}
<style>
 h2{font-size:var(--size-head);margin:22px 0 8px;color:var(--main)}
 .line1{display:grid;gap:8px;margin-left:6px;padding-left:12px;border-left:3px solid var(--mint-deep)}
 .ev{min-width:0;border:1px solid var(--line);border-radius:16px;background:var(--white);overflow:hidden}.ev.on{border-color:var(--main)}
 .ro{display:flex;align-items:center;gap:10px;width:100%;min-height:62px;padding:8px 11px!important;border:0!important;border-radius:0!important;background:none!important;text-align:left;font-weight:400!important}.ro :global(svg){width:42px;flex:none}
 .ro span{flex:1;min-width:0}.ro b,.ro small{display:block;line-height:1.4}.ro b{font-size:var(--size-body);color:var(--ink)!important;text-wrap:pretty}small{font-size:var(--size-small);font-weight:400;color:var(--sub)}
 em{flex:none;font:700 var(--size-note)/1.6 sans-serif;border-radius:10px;padding:2px 9px;background:var(--mint);color:var(--main)}em.plain{background:var(--canvas);color:var(--ink)}em.bad{background:var(--rose);color:var(--notice-ink)}
 .op{padding:0 12px 12px}.pl{border-radius:12px;padding:8px 12px 10px;margin-top:8px;background:var(--paper)}.pl.y{background:var(--active);border:2px solid var(--main)}.pl small{display:block}.pl.y small{color:var(--main);font-weight:700}.pl b{font-size:var(--size-body);color:var(--ink)!important}.pl p{margin:2px 0 0;font-size:var(--size-text);line-height:1.5}
 dl{display:grid;grid-template-columns:auto 1fr;gap:5px 14px;margin:12px 2px 0;font-size:var(--size-text);line-height:1.55}dt{color:var(--sub)}dd{margin:0}.told{white-space:pre-line;overflow-wrap:anywhere;display:-webkit-box;-webkit-box-orient:vertical;-webkit-line-clamp:3;line-clamp:3;overflow:hidden}
 .to{width:100%;min-height:46px;margin-top:12px;border:2px solid var(--main)!important;border-radius:23px!important;font-size:var(--size-body)!important;color:var(--main)!important}.none{margin:18px 2px;color:var(--sub)}
</style>
