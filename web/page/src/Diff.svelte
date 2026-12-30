<script lang="ts">
 // What one item changed: the way it went before and the way it goes now, one under the other in the same places, so that the difference is seen without reading.
 // A real screen or result says it best (`view`); the way as boxes is only for an item that has neither.
 // Only what is new wears the strong colour. Columns run in order; two columns of the same height are joined row by row, any others all to all.
 import Dino from './Dino.svelte'
 import {figure} from './Figure.svelte'
 import View from './View.svelte'
 import type {Diff,Step} from './structure'
 let {diff,shots}:{diff:Diff;shots?:{[name:string]:string}}=$props()
 const mid=(i:number,n:number)=>(i+.5)*100/n
 const roads=(a:Step[],b:Step[])=>a.length===b.length?a.map((_,i)=>[mid(i,a.length),mid(i,b.length)]):a.flatMap((_,i)=>b.map((_,j)=>[mid(i,a.length),mid(j,b.length)]))
 const fresh=(f:Step[][],i:number)=>f[i].some(s=>s.new)
</script>
{#snippet way(title:string,w:Diff['was'],now:boolean)}<div class="way" class:now data-way={now?'now':'was'}><p><b>{title}</b><span>{w.says}</span></p>
 {#if w.view}<View v={w.view} {shots}/>{:else}<div class="flow" role="group" aria-label={title}>{#each w.flow as col,i}{#if i}<svg class="road" class:fresh={fresh(w.flow,i)} viewBox="0 0 20 100" preserveAspectRatio="none" aria-hidden="true">{#each roads(w.flow[i-1],col) as [a,b]}<path d={`M1 ${a}L15 ${b}`} vector-effect="non-scaling-stroke"/>{/each}</svg><div class="tips" class:fresh={fresh(w.flow,i)} aria-hidden="true">{#each col as _}<i></i>{/each}</div>{/if}
  <div class="col">{#each col as s}<div class="step" class:new={s.new}>{#if s.art?.startsWith('dino:')}<Dino s={+s.art.slice(5)}/>{:else if s.art}<svg viewBox="-28 -52 56 56" aria-hidden="true">{@render figure(s.art)}</svg>{/if}<b>{s.name}</b>{#if s.sub}<small>{s.sub}</small>{/if}</div>{/each}</div>{/each}</div>{/if}</div>{/snippet}
<div class="diff">{@render way('変更前',diff.was,false)}{@render way('変更後',diff.now,true)}</div>
<style>
 .step{--dino:46px}
 .diff{margin:0 -9px;border-radius:16px;overflow:hidden}
 .way{padding:10px 10px 14px;background:var(--tint)}.way.now{padding-bottom:26px;background:radial-gradient(120% 34px at 40% 100%,var(--hill) 98%,transparent) no-repeat,linear-gradient(var(--cream) 55%,var(--sand))}
 p{display:flex;align-items:center;gap:9px;margin:0 0 9px;font-size:var(--size-text);line-height:1.4;color:var(--ink)}p b{flex:none;padding:2px 10px;border-radius:12px;background:var(--gray);color:var(--white)!important;font-size:var(--size-note)}.now p b{background:var(--notice)}.now p span{font-weight:700}
 .flow{display:flex;align-items:stretch;min-height:104px}.col{flex:1 1 0;min-width:0;display:flex;flex-direction:column}
 .step{flex:1 1 0;display:flex;flex-direction:column;align-items:center;justify-content:center;margin:3px 0;padding:5px 0;border:2.5px solid var(--off);border-radius:14px;background:var(--blank);color:var(--ink);text-align:center;line-height:1.3}.now .step{border-color:var(--mascot);background:var(--white)}
 .step svg{width:34px;height:32px}.step b{font-size:var(--size-small);color:inherit!important;word-break:auto-phrase;overflow-wrap:anywhere}.step small{font-size:var(--size-note);word-break:auto-phrase;overflow-wrap:anywhere}
 .now .step.new{border-color:var(--notice);background:var(--peach)}
 .road{flex:none;width:15px;height:auto;overflow:visible}.road path{fill:none;stroke:var(--gray);stroke-width:2}.now .road path{stroke:var(--wire)}.now .road.fresh path{stroke:var(--notice);stroke-width:2.5}
 .tips{flex:none;width:8px;display:flex;flex-direction:column}.tips i{flex:1 1 0;display:flex;align-items:center}.tips i::after{content:'';border:5px solid transparent;border-left:7px solid var(--gray);border-right:0}.now .tips i::after{border-left-color:var(--wire)}.now .tips.fresh i::after{border-left-color:var(--notice)}
</style>
