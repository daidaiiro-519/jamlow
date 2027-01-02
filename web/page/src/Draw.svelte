<script lang="ts">
 // A result without a screen of its own, drawn from what was really measured: what was done, then one row for each thing that came of it.
 // Its ground is white, unlike the card around it, and it has one frame.
 import type {Draw} from './format-change'
 import {who,mark} from './Signs.svelte'
 import {pin} from './View.svelte'
 let {d,alt,pins=[]}:{d:Draw;alt:string;pins?:{line?:number}[]}=$props()
 const most=$derived(Math.max(...d.rows.map(r=>Math.max(r.bar?.n??0,r.goal?.n??0)),0)||1)
 const two=$derived(d.rows.some(r=>r.same||r.turn))
</script>
<div class="draw" role="group" aria-label={alt}>
 {#if d.do}<div class="do"><b>{d.do}</b><svg viewBox="0 0 24 24" aria-hidden="true"><path d="M8 12V5.500a2 2 0 0 1 4 0V11l6 1.300c1.500.3 2.300 1.500 2 3L19 22h-8.500l-5-6.500c-1.200-1.700.8-3.300 2.500-2z" fill="var(--white)" stroke="var(--ink)" stroke-width="1.800" stroke-linejoin="round"/></svg></div><svg class="down" viewBox="0 0 24 16" aria-hidden="true"><path d="M12 1V13M6 8l6 6 6-6" fill="none" stroke="var(--wire)" stroke-width="3" stroke-linecap="round" stroke-linejoin="round"/></svg>{/if}
 {#if d.sides&&two}<div class="two heads"><i></i><span>{d.sides[0]}</span><i></i><span>{d.sides[1]}</span></div>{/if}
 {#each d.rows as r,i (i)}{@const q=pins.findIndex(p=>p.line===i)}<div class="row" class:pinned={pins.length>0}>
  {#if r.bar}<div class="bar"><p>{#if r.art}{@render who(r)}{/if}<span>{r.name}</span><b>{r.bar.text}</b></p><div class="amount">{#if r.bar.n}<u style:width={100*r.bar.n/most+'%'}></u>{/if}{#if r.goal}<i style:left={100*r.goal.n/most+'%'}></i>{/if}</div>{#if r.goal}<small style:margin-left="min({100*r.goal.n/most}%,calc(100% - 8em))">▲ {r.goal.text}</small>{/if}</div>
  {:else if r.same||r.turn}{@const [a,b]=(r.same??r.turn)!}<div class="two" class:differ={r.same&&a!==b}><span class="name">{#if r.art}{@render who(r)}{/if}{r.name}</span><b>{a}</b><i>{r.turn?'→':a===b?'＝':'≠'}</i><b class:after={!!r.turn}>{b}</b></div>
  {:else}<div class="state {r.mark}">{@render who({art:r.art??'check',off:r.mark==='off'})}<span>{r.name}<b>{r.state}</b></span>{@render mark(r.mark!)}</div>{/if}
  {#if q>=0}<em aria-hidden="true">{pin(q)}</em>{/if}</div>{/each}
</div>
<style>
 .draw{box-sizing:border-box;display:grid;grid-template-columns:minmax(0,1fr);gap:11px;padding:13px 11px;border:3px solid var(--area);border-radius:16px;background:var(--white);color:var(--ink);font-size:var(--size-small);line-height:1.4;word-break:auto-phrase;overflow-wrap:anywhere}
 b{color:inherit!important;font-weight:700}p{margin:0}
 .do{position:relative;justify-self:center;max-width:88%;padding:7px 24px;border-radius:20px;background:var(--main);color:var(--white);text-align:center;font-size:var(--size-text)}.do svg{position:absolute;right:-9px;bottom:-11px;width:29px}.down{justify-self:center;width:22px;height:15px;margin:-4px 0}
 .row{position:relative;min-width:0}.pinned{padding-right:31px}em{position:absolute;right:0;top:50%;translate:0 -50%;width:24px;height:24px;border-radius:50%;display:grid;place-items:center;background:var(--main);color:var(--white);font:700 var(--size-small)/1 sans-serif}
 .state{display:grid;grid-template-columns:40px minmax(0,1fr) 28px;gap:9px;align-items:center}.state>:global(svg){width:100%;height:36px}.state>:global(svg:last-child){height:28px}.state b{display:block;font-size:var(--size-text)}.state.no b{color:var(--notice-ink)!important}.state.off{color:var(--sub)}
 .two{display:grid;grid-template-columns:minmax(0,.68fr) minmax(0,1fr) 15px minmax(0,1fr);gap:5px 3px;align-items:center}.two b{display:grid;place-items:center;min-height:24px;padding:5px 0;border:2px solid var(--wire);border-radius:10px;text-align:center}.two i{font:700 var(--size-head)/1 sans-serif;color:var(--wire);text-align:center}.two b.after{border-color:var(--notice);color:var(--notice-ink)!important}.differ b{border-color:var(--cloth)}.differ i{color:var(--cloth)}.name :global(svg){display:block;width:32px;height:29px}
 .heads{padding-right:31px;text-align:center;font-weight:700;color:var(--sub)}.draw:not(:has(.pinned)) .heads{padding-right:0}
 .bar p{display:flex;align-items:center;gap:7px;margin:0 0 4px}.bar p :global(svg){width:32px;height:29px;flex:none}.bar p span{flex:1;min-width:0}.bar p b{font-size:var(--size-text);white-space:nowrap}
 .amount{position:relative;height:20px;border-radius:10px;background:var(--white);box-shadow:inset 0 0 0 2px var(--wire)}.amount u{position:absolute;inset:0 auto 0 0;margin:0!important;border:0!important;box-shadow:none!important;min-width:10px;border-radius:10px;background:var(--wire)}.amount i{position:absolute;top:-4px;bottom:-4px;width:3px;translate:-50% 0;background:var(--cloth);box-shadow:0 0 0 1.5px var(--white)}.bar small{display:block;width:max-content;translate:-.5em 0;font-size:var(--size-note);font-weight:700;color:var(--notice-ink)}
 @media(min-width:600px){.draw{width:100%;max-width:560px;margin:0 auto}}
</style>
