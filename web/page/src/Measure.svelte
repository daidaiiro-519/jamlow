<script lang="ts">
 // Whether the person can stay with the product: what they decided, beside what had to be decided again (`week`), and what they had to say more than once (`same`). A row that opens shows the reasons.
 import Art from './Art.svelte'
 import type {Measure,Row} from './measure'
 const day=(t:number)=>new Date(t).toLocaleDateString('ja-JP',{month:'long',day:'numeric'})
 let {m,part,go}:{m:Measure;part:'week'|'same';go:(id:string)=>void}=$props()
 let open=$state(false), shown=$state(''), top=$derived(Math.max(1,...m.same.map(r=>r.before+(r.after??0)))), most=$derived(Math.max(1,...m.rows.map(r=>r.all),m.again.all))
</script>
{#snippet cells(r:Row)}<b>{r.name}</b><span>{r.week}</span><span class="was">{m.had?r.last:'−'}</span><span class="all">{r.all}</span><i aria-hidden="true"><u style:width={`${100*r.all/most}%`}></u></i>{/snippet}
{#snippet arrow()}<svg viewBox="0 0 24 24" aria-hidden="true"><path d="M5 9l7 7 7-7" fill="none" stroke="currentColor" stroke-width="2.600" stroke-linecap="round" stroke-linejoin="round"/></svg>{/snippet}
{#if part==='week'}<div class="measure">
 <div class="head"><b></b><span>今週</span><span>先週</span><span>合計</span></div>
 {#each m.rows as r}<div class="row">{@render cells(r)}</div>{/each}
 {#if m.causes.length}<button class="row again" aria-expanded={open} onclick={()=>open=!open}>{@render cells(m.again)}{@render arrow()}</button>
  {#if open}<div class="causes">{#each m.causes as c (c.key)}<button onclick={()=>go(c.id)}><Art kind={c.art}/><span><b>{c.title}</b><small>{c.what}</small>{#if c.said}<q>{c.said}</q>{/if}</span></button>{/each}</div>{/if}
 {:else}<div class="row again">{@render cells(m.again)}</div>{/if}
</div>
{:else}<div class="measure same">
 <div class="head two"><b></b><span>対策前</span><span>対策後</span></div>
 {#each m.same as r (r.id)}<button class="row two" aria-expanded={shown===r.id} onclick={()=>shown=shown===r.id?'':r.id}><b>{r.name}{#if r.after}<small>再発</small>{/if}</b><span class="was">{r.before}</span><span class:ng={r.after}>{r.after??'−'}</span>{@render arrow()}<i aria-hidden="true"><u style:width={`${100*r.before/top}%`}></u>{#if r.after}<u class="over" style:width={`${100*r.after/top}%`}></u>{/if}</i></button>
  {#if shown===r.id}<div class="steps">{#each r.steps as s}<p class:fix={s.fix}><time>{day(s.at)}</time>{#if s.fix}<span>対策：{s.fix}</span>{:else}<q>{s.said}</q>{/if}</p>{/each}</div>{/if}{/each}
</div>{/if}
<style>
 .measure{border:1px solid var(--line);border-radius:18px;background:var(--white);overflow:hidden}
 .head,.row{display:grid;grid-template-columns:1fr 46px 46px 46px 18px;align-items:center;gap:2px 4px;padding:10px 12px 12px 14px;text-align:right}.head{padding-block:9px 0;font-size:var(--size-small);color:var(--sub)}
 .row b{text-align:left;font-size:var(--size-body);color:var(--ink)}.row span{font-size:var(--size-title);font-weight:700;color:var(--ink)}.row .was,.row .all{font-weight:400}.row .was{color:var(--sub)}
 .row i{grid-column:1/-1;height:6px;border-radius:3px;background:var(--active);overflow:hidden}.row u{display:block;margin:0;height:100%;min-width:3px;border-radius:3px;background:var(--mascot)}
 .again{width:100%;box-sizing:border-box;border:0!important;border-top:1px solid var(--line)!important;border-radius:0!important;background:none!important}.again u{background:var(--back)}.again svg{grid-column:5;grid-row:1;width:18px;color:var(--main);transition:transform .15s}.again[aria-expanded=true] svg{transform:rotate(180deg)}
 .causes{border-top:1px solid var(--line);background:var(--blank)}.causes button{display:flex;gap:11px;align-items:flex-start;width:100%;box-sizing:border-box;min-height:62px;padding:10px 13px;border:0!important;border-radius:0!important;background:none!important;text-align:left;font-weight:400}.causes button+button{border-top:1px solid var(--line)!important}
 .causes :global(svg){width:42px;flex:none}.causes span{flex:1;min-width:0}.causes b,.causes small{display:block;line-height:1.45}.causes b{font-size:var(--size-body);color:var(--ink)}.causes small{font-size:var(--size-small);font-weight:700;color:var(--notice-ink)}.causes q{quotes:none;white-space:pre-line;overflow-wrap:anywhere;display:-webkit-box;-webkit-box-orient:vertical;-webkit-line-clamp:3;line-clamp:3;overflow:hidden;margin-top:3px;font-size:var(--size-text);line-height:1.5;color:var(--ink)}
 .two{grid-template-columns:1fr 50px 50px 18px}.same .row{width:100%;box-sizing:border-box;border:0!important;border-radius:0!important;background:none!important}.same .row+.row,.steps+.row{border-top:1px solid var(--line)!important}.row small{margin-left:6px;font-size:var(--size-small);color:var(--notice-ink);white-space:nowrap}.row .ng{color:var(--notice-ink)}.same .row i{display:flex}.same .row u{min-width:0;border-radius:0}.same .over{background:var(--back)}.same .row svg{grid-column:4;grid-row:1;width:18px;color:var(--main);transition:transform .15s}.same .row[aria-expanded=true] svg{transform:rotate(180deg)}
 .steps{display:grid;gap:9px;padding:12px 14px 14px;border-top:1px solid var(--line);background:var(--blank)}.steps p{display:grid;grid-template-columns:66px 1fr;gap:4px;margin:0;font-size:var(--size-text);line-height:1.5}.steps time{font-size:var(--size-small);line-height:1.7;color:var(--sub);white-space:nowrap}.steps q{quotes:none;white-space:pre-line;overflow-wrap:anywhere;display:-webkit-box;-webkit-box-orient:vertical;-webkit-line-clamp:3;line-clamp:3;overflow:hidden}.steps .fix{margin:0 -5px;padding:8px 5px;border-radius:12px;background:var(--mint);font-weight:700}.steps .fix,.steps .fix time{color:var(--main)}
</style>
