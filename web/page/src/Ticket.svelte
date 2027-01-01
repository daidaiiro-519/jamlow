<script lang="ts">
 // One item of the backlog as a ticket: who takes it on the stub, its name and how far it is beside it. Only the stub has a colour, and only what waits for the person is orange. In the session it holds what can be done (`children`) too, and a press puts it on the stage.
 import type {Snippet} from 'svelte'
 import {fig} from './band'
 import type {Member,Work} from './session'
 let {id,title,line='',work,late=false,unread=false,on=false,onclick,children}:{id:string;title:string;line?:string;work?:Work;late?:boolean;unread?:boolean;on?:boolean;onclick?:()=>void;children?:Snippet}=$props()
 const look=$derived(work&&(work.state==='play'||work.state==='you')?'hold':'watch')
</script>
{#snippet face()}<i>{#if work}{@html fig(work.who as Member,look)}{:else}<svg class="ok" viewBox="0 0 24 24" aria-hidden="true"><circle cx="12" cy="12" r="11" fill="var(--main)"/><path d="M7 12.500l3.500 3.500 6.500-7" fill="none" stroke="var(--white)" stroke-width="2.600" stroke-linecap="round" stroke-linejoin="round"/></svg>{/if}</i><span><b>{title}{#if unread}<em>新着</em>{/if}</b>{#if line}<small class:late>{line}</small>{/if}{#if children}<span class="acts">{@render children()}</span>{/if}</span>{/snippet}
{#if children}<div class="ticket" class:you={work?.state==='you'} class:on data-work={id} data-who={work?.who}>{#if onclick}<button class="choose" aria-pressed={on} aria-label={`${title}をステージに表示`} {onclick}></button>{/if}{@render face()}</div>
{:else}<button class="made ticket" class:you={work?.state==='you'} data-id={id} {onclick}>{@render face()}</button>{/if}

<style>
 .ticket{box-sizing:border-box;--stub:var(--cream);--edge:color-mix(in srgb,var(--wood) 32%,var(--cream));position:relative;display:grid;grid-template-columns:74px minmax(0,1fr);width:100%;min-height:66px;margin:0;padding:0!important;border:0!important;border-radius:14px!important;text-align:left;color:var(--ink);background:linear-gradient(90deg,var(--stub) 74px,var(--white) 74px);box-shadow:inset 0 0 0 1.5px var(--edge)}
 .ticket:hover{background:linear-gradient(90deg,var(--stub) 74px,var(--white) 74px)}.you{--stub:var(--peach);--edge:color-mix(in srgb,var(--back) 62%,var(--cream))}.ticket:focus-visible{outline:3px solid var(--focus);outline-offset:1px}
 .ticket:before,.ticket:after{content:'';position:absolute;left:66px;width:16px;height:9px;box-sizing:border-box;background:var(--white);border:1.5px solid var(--edge)}.ticket:before{top:-1px;border-top:0;border-radius:0 0 9px 9px}.ticket:after{bottom:-1px;border-bottom:0;border-radius:9px 9px 0 0}
 i{position:relative;display:grid;place-items:center}i:after{content:'';position:absolute;right:-1px;top:12px;bottom:12px;border-left:2px dashed var(--edge)}i :global(.bd){width:52px;height:50px}.ok{width:30px;height:30px}
 span{align-self:center;min-width:0;padding:8px 12px 8px 16px}b{display:block;font-size:var(--size-body);line-height:1.4;color:var(--main);word-break:auto-phrase;overflow-wrap:anywhere}small{display:block;font-size:var(--size-small);line-height:1.5;font-weight:400;color:var(--sub);overflow-wrap:anywhere}.you small,.late{color:var(--notice-ink);font-weight:700}
 em{display:inline-block;margin-left:7px;padding:1px 8px;border-radius:9px;background:var(--cloth);color:var(--white);font:700 var(--size-note)/1.6 sans-serif;white-space:nowrap}
 .on{--edge:var(--main);box-shadow:inset 0 0 0 2px var(--main)}
 .choose{position:absolute;inset:0;z-index:1;width:100%;min-height:0;margin:0;padding:0!important;border:0!important;border-radius:14px!important;background:none!important;box-shadow:none}.choose:focus-visible{outline:3px solid var(--focus);outline-offset:1px}
 .acts{position:relative;z-index:2;display:block;width:max-content;max-width:100%;padding:0}.acts:not(:empty){margin-top:7px}.acts :global(.act){display:inline-flex;align-items:center;min-height:44px;margin:0;padding:0 14px!important;font-size:var(--size-text);white-space:nowrap}.acts :global(small.act){min-height:0;padding:0!important;color:var(--main);font-weight:700}
 @media(min-width:744px){div.ticket>span{display:grid;grid-template-columns:1fr auto;align-items:center;align-self:stretch;align-content:center;column-gap:16px}div.ticket .acts{grid-column:2;grid-row:1/3;margin:0}}
</style>
