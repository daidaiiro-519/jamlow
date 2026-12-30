<script lang="ts">
 // The frame every item's 完成イメージ sits in: the switch between plans, the picture and the comparison, always in this order.
 // On a wide screen the plans stand at the left of the picture, the chosen one with what it does and why it is recommended (wide.css).
 // Only the picture is each item's own. A new item uses this frame, never its own copy of it.
 import type {Snippet} from 'svelte'
 import {app} from './state.svelte'
 import Compare from './Compare.svelte'
 let {options,at,turn,pick='',current='',table,above,about,children}:{options:string[];at:number;turn:(i:number)=>void;pick?:string;current?:string;table?:{head:string[];rows:string[][]};above?:Snippet;about?:Snippet;children:Snippet}=$props()
 // With an odd number of plans, the recommended or adopted one takes the first row.
 let first=$derived(options.length%2?options.findIndex(q=>q===pick||q===current):-1)
</script>
<div class:beside={app.wide&&options.length>1}>
{#if options.length>1}<div class="tools">{#each options as q,i}<button class:first={i===first} aria-pressed={at===i} onclick={()=>turn(i)}>{#if q===pick}<i class="rec">推奨</i>{/if}{q}{#if q===current}<small>採用中の案</small>{/if}</button>{#if app.wide&&at===i}<div class="about">{@render about?.()}{@render above?.()}</div>{/if}{/each}</div>{/if}
{#if !app.wide}{@render above?.()}{/if}
<div class="sheet">{@render children()}{#if table}<Compare {table} pick={options.indexOf(pick)}/>{/if}</div>
</div>
<style>
 .tools{display:grid;grid-template-columns:1fr 1fr;gap:8px;margin:12px 0 10px}button{min-height:44px;line-height:1.35}small{display:block;font-size:var(--size-note);font-weight:400}.first{grid-column:1/-1;order:-1}
 .sheet{border-radius:22px;overflow:hidden;background:var(--white);margin:6px 0 20px;box-shadow:0 8px 26px var(--shade-soft)}
</style>
