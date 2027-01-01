<script lang="ts">
 // The next thing to do on this screen, always at the same place. The mascot beside it opens the entry for wishes.
 import Ask from './Ask.svelte'
 import {app} from './state.svelte'
 import type {Button,Next} from './next'
 let {n}:{n:Next}=$props()
</script>
{#snippet one(b:Button,look:string)}<button class={look} data-hold={b.sends&&!!app.sending||undefined} disabled={b.sends&&!app.ready} onclick={b.go}>{b.name}</button>{/snippet}
<div class="nextbar" role="group" aria-label="次の操作"><p><small>{n.small}</small> <b>{n.text}</b></p><div class="acts"><Ask/>{#if n.also}{@render one(n.also,'re')}{/if}{@render one(n.main,'go')}</div></div>

<style common>
 .nextbar{position:fixed;z-index:4;left:0;right:0;bottom:0;padding:9px 14px calc(8px + env(safe-area-inset-bottom));border-top:1px solid var(--line);background:var(--white);box-shadow:0 -8px 18px var(--shade-soft)}
 .nextbar p{display:-webkit-box;-webkit-box-orient:vertical;-webkit-line-clamp:2;line-clamp:2;overflow:hidden;max-width:592px;margin:0 auto 7px;text-align:center;font-size:var(--size-text);line-height:1.45}.nextbar small{margin-right:8px;font-size:var(--size-small);font-weight:700;color:var(--notice-ink)}.nextbar b{font-weight:600;color:var(--ink)}
 .nextbar .acts{display:flex;gap:9px;max-width:592px;margin:0 auto}.nextbar .acts>:is(.go,.re){min-height:50px;margin:0;border-radius:26px!important;padding:0 10px!important}.nextbar .go{flex:2 1 0;font-size:var(--size-head)!important}
 .nextbar .re{flex:1 1 0;border:1px solid var(--outline);color:var(--main);white-space:nowrap;background:var(--white);font-size:var(--size-text)!important;font-weight:700}
</style>
