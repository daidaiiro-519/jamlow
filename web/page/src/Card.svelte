<script lang="ts">
 // One point to look at: its name and what it says. With `onclick` the whole card is one button and opens what stands behind the point.
 import type {Snippet} from 'svelte'
 let {name,look,onclick,children}:{name:string;look:keyof typeof LOOKS;onclick?:()=>void;children:Snippet}=$props()
 const LOOKS={playback:['var(--peach)','M11 17a6.500 6.500 0 1 0 2-4.700M12 8v5h5M16 14l5 3-5 3z'],week:['var(--sky)','M11 25v-6M17 25V10M23 25v-10'],progress:['var(--mint)','M12 26V9l12 4-12 4'],same:['var(--peach)','M23 21a7 7 0 1 1-1-8M23 9v5h-5'],usage:['var(--sky)','M11 25v-6M17 25V10M23 25v-10'],next:['var(--mint)','M14 25h6M13 20a6 6 0 1 1 8 0z']}
</script>
{#snippet inside()}<strong><svg viewBox="0 0 34 34" aria-hidden="true"><circle cx="17" cy="17" r="15" fill={LOOKS[look][0]}/><path d={LOOKS[look][1]} fill="none" stroke="var(--main-deep)" stroke-width="2.400" stroke-linecap="round" stroke-linejoin="round"/></svg>{name}{#if onclick}<svg class="to" viewBox="0 0 24 24" aria-hidden="true"><path d="M9 5l7 7-7 7" fill="none" stroke="currentColor" stroke-width="2.600" stroke-linecap="round" stroke-linejoin="round"/></svg>{/if}</strong>{@render children()}{/snippet}
{#if onclick}<button class="point" data-look={look} {onclick}>{@render inside()}</button>{:else}<div class="point" data-look={look}>{@render inside()}</div>{/if}
<style>
 .point{display:flex;flex-direction:column;justify-content:flex-start;align-items:stretch;width:100%;height:100%;box-sizing:border-box;margin:0;padding:12px 14px 14px!important;border:1px solid var(--line)!important;border-radius:18px!important;overflow:hidden;background:var(--white);color:var(--ink);text-align:left;font-weight:400!important;font-size:var(--size-text)!important;line-height:1.6;word-break:auto-phrase}
 strong{display:flex;align-items:center;gap:9px;margin:0 0 8px;font-size:var(--size-body);color:var(--main)}strong svg{width:32px;height:32px;flex:none}strong .to{width:22px;height:22px;margin-left:auto}
</style>
