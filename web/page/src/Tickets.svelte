<script lang="ts">
 // The works of the session, one ticket each: its name, how far it is and the face of the one who takes it. From three on they stand in a row to swipe, or all at once.
 import {fig} from './band'
 import {members} from './session'
 import {badly,markOf,type Event,type Ticket} from './stage'
 let {list,chosen,told,pick}:{list:Ticket[];chosen:string;told:(id:string)=>Event[];pick:(id:string)=>void}=$props()
 let whole=$state(false),row=$state<HTMLElement>()
 const strip=$derived(list.length>2&&!whole)
 // The chosen one is in sight, however far back it stands.
 $effect(()=>{const e=strip&&row?.querySelector<HTMLElement>(`[data-ticket="${CSS.escape(chosen)}"]`);if(e&&row)row.scrollLeft=e.offsetLeft-(row.clientWidth-e.clientWidth)/2})
</script>
<div class="its" class:strip class:one={list.length===1} bind:this={row} role="group" aria-label="作業中のアイテム">{#each list as w (w.id)}{@const l=told(w.id)}<button data-ticket={w.id} class:ask={w.state==='you'||w.state==='stop'||badly(l)} aria-pressed={w.id===chosen} aria-label={`${w.title}、${markOf(w,l)}、担当は${members[w.who].name}`} onclick={()=>pick(w.id)}><b>{w.title}</b><span><i>{@html fig(w.who,badly(l)?'sad':'hold')}</i><em>{markOf(w,l)}</em></span></button>{/each}</div>
{#if list.length>2}<button class="quiet all" onclick={()=>whole=!whole}>{whole?'1列に戻す':`${list.length}件をすべて表示`}</button>{/if}

<style>
 .its{position:relative;display:grid;grid-template-columns:repeat(auto-fill,minmax(136px,1fr));gap:10px;margin:0 0 10px}.its.one{grid-template-columns:minmax(0,320px);justify-content:center}
 button[data-ticket]{--hole:calc(100% - 43px);--cut:radial-gradient(circle 7px at 0 var(--hole),transparent 96%,var(--face)) 0/51% 100% no-repeat,radial-gradient(circle 7px at 100% var(--hole),transparent 96%,var(--face)) 100%/51% 100% no-repeat;display:flex;flex-direction:column;justify-content:space-between;gap:2px;min-width:0;min-height:80px;margin:0;padding:8px 10px 6px 14px!important;border:0!important;border-radius:6px;background:var(--peach);box-shadow:none;color:var(--mascot-ink);text-align:left;font:400 var(--size-text)/1.4 sans-serif;-webkit-mask:var(--cut);mask:var(--cut);cursor:pointer}
 button[data-ticket]:hover{background:var(--peach)}button[data-ticket][aria-pressed=true]{background:var(--mascot-yellow);color:var(--mascot-ink)}button[data-ticket]:focus-visible{outline:3px solid var(--focus);outline-offset:-3px}
 .its b{display:block;word-break:auto-phrase;overflow-wrap:anywhere}.its span{display:flex;align-items:center;gap:5px;box-sizing:border-box;min-height:36px;border-top:2px dashed var(--wood);line-height:1.25;font-weight:700}.its i{flex:none;display:block;width:38px;height:36px}.its em{min-width:0;font-style:normal;overflow-wrap:anywhere}.ask em{color:var(--notice-ink)}
 .strip{display:flex;overflow-x:auto;scroll-snap-type:x proximity;margin:0 -14px 2px;padding:0 14px 6px}.strip button[data-ticket]{flex:0 0 max(144px,42%);max-width:260px;scroll-snap-align:center}
 .all{display:block;min-height:44px;margin:0 auto 8px;padding:4px 16px}
</style>
