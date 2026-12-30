<script lang="ts">
 // How the change works, as the stops of one road through the hills, each with its explanation beside it.
 import Dino from './Dino.svelte'
 import type {Row} from './structure'
 let {list,title,s=0,done=false}:{list:Row[];title:string;s?:number;done?:boolean}=$props()
</script>
{#if list.length}<section class="trail" class:done><h4>{title}</h4>{#if !done}<Dino {s}/>{/if}
 <ol>{#each list as r,i}<li><u aria-hidden="true">{#if done}<svg viewBox="0 0 26 26"><path d="M7.500 13.500l4 4 7.500-9"/></svg>{:else}{i+1}{/if}</u><div><b>{r.name}</b><span>{r.note}</span></div></li>{/each}</ol>
 <svg class="land" viewBox="0 0 360 44" preserveAspectRatio="none" aria-hidden="true"><path d="M0 20Q80-2 180 14T360 6V44H0Z" fill="var(--sand)"/><path d="M0 34Q90 18 190 28T360 20V44H0Z" fill="var(--hill)"/></svg></section>{/if}
<style>
 .trail{position:relative;margin:12px -9px 0;padding:14px 12px 74px;border-radius:16px;background:var(--cream);overflow:hidden;--dino:58px}.trail.done{padding-bottom:50px;background:var(--tint)}
 h4{margin:0 2px 12px;font-size:var(--size-body);line-height:1.5;color:var(--mascot-ink)}.trail>:global(.dino){position:absolute;z-index:1;right:18px;bottom:9px}
 ol{position:relative;z-index:1;list-style:none;margin:0;padding:0;display:grid;gap:10px}li{position:relative;display:grid;grid-template-columns:28px 1fr;gap:9px;align-items:center}
 li:not(:first-child)::before,li:not(:last-child)::after{content:'';position:absolute;left:12.5px;top:-5px;bottom:50%;border-left:3px dotted var(--mascot)}li:not(:last-child)::after{top:50%;bottom:-5px}u{position:relative;z-index:1;margin:0!important;width:28px;height:28px;border-radius:14px;background:var(--main);color:var(--white);display:grid;place-items:center;text-decoration:none;font:700 var(--size-text)/1 sans-serif;box-shadow:0 0 0 3px var(--cream)}.done u{box-shadow:0 0 0 3px var(--tint)}u path{fill:none;stroke:var(--white);stroke-width:3;stroke-linecap:round;stroke-linejoin:round}
 div{min-width:0;padding:9px 13px 10px;border-radius:14px;background:var(--white);box-shadow:0 2px 8px var(--shade-soft)}b{display:block;font-size:var(--size-body);line-height:1.45;color:var(--ink)!important;word-break:auto-phrase;overflow-wrap:anywhere}span{display:block;font-size:var(--size-text);line-height:1.5;color:var(--sub);word-break:auto-phrase}
 .land{position:absolute;left:0;bottom:0;width:100%;height:44px}.trail:not(.done) .land{height:54px}
</style>
