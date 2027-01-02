<script lang="ts">
 // On the screen of the work itself the character also says that nothing is asked of the person; not on the home, where something else may be, and not once no word came.
 // What Claude is doing now, drawn as the way of the goal: the finished stages, the one being worked on with the character at work, and those to come.
 // With `asks` the work stands still for the person: the character holds out what they have to do, since when is `since`.
 import type {Snippet} from 'svelte'
 import Dino from './Dino.svelte'
 import Wished from './Wished.svelte'
 import {longer} from './land'
 import {ago,named,reasonOf} from './doing'
 import type {Situation} from './rules'
 let {w,now,title=named(w),onclick,wish,asks,since}:{w:Situation&{steps?:string[];step?:number};now:number;title?:string;onclick?:()=>void;asks?:Snippet;since?:string;wish?:{said:string;more:number}}=$props()
 let d=$derived({steps:w.steps??[w.state!],step:w.step??0}), n=$derived(d.steps.length), width=$state(0), W=$derived(longer(width)), x=(i:number)=>W*(i+.5)/n, late=$derived(w.act==='stop'), at=$derived(`${x(d.step)/W*100}%`), fold=$derived(!!wish&&x(d.step)>.39*W&&x(d.step)<=.56*W)
</script>
{#snippet inside()}<span class="name">{title}{#if onclick}<svg viewBox="0 0 24 24" aria-hidden="true"><path d="M9 5l7 7-7 7" fill="none" stroke="currentColor" stroke-width="2.800" stroke-linecap="round" stroke-linejoin="round"/></svg>{/if}</span><span class="when" class:late>{since??(w.act==='play'?ago:reasonOf)(w,now)}</span>{#if asks}<div class="asks" style:--at={at}>{@render asks()}</div>{/if}
 <i class="land" bind:clientWidth={width}><svg viewBox="0 0 {W} 92" aria-hidden="true"><g transform="scale({W/360} 1)"><path d="M0 58Q80 36 180 52T360 42V82H0Z" fill="var(--sand)"/><path d="M0 74Q90 58 190 70T360 64V92H0Z" fill="var(--hill)"/></g>
  <path d={`M${x(0)} 70H${x(n-1)}`} stroke="var(--white)" stroke-width="7" stroke-linecap="round"/>{#if d.step}<path d={`M${x(0)} 70H${x(d.step)}`} stroke="var(--main)" stroke-width="7" stroke-linecap="round"/>{/if}
  {#each d.steps as _,i}<circle class:beat={i===d.step&&!late&&!asks} cx={x(i)} cy="70" r="11" fill={i<d.step?'var(--main)':i===d.step?'var(--notice)':'var(--white)'} stroke={i<d.step?'var(--main)':i===d.step?'var(--notice)':'var(--outline)'} stroke-width="3"/>{#if i<d.step}<path d={`M${x(i)-5.500} 70l4 4 7.500-8`} fill="none" stroke="var(--white)" stroke-width="3" stroke-linecap="round" stroke-linejoin="round"/>{/if}{/each}</svg><i class="walker" style:left={at}><Dino s={asks?3:1} still={late}/></i>{#if !late&&!onclick&&!asks}<i class="tell" class:left={x(d.step)>.56*W} class:fold style:--at={at}>{#if fold}今は<wbr/>操作不要です{:else}今は操作不要です{/if}</i>{/if}</i>
 <ol style:--n={n}>{#each d.steps as s,i}<li class:cur={i===d.step} class:next={i>d.step} aria-current={i===d.step?'step':undefined}>{s}</li>{/each}</ol>{#if wish}<div class="wish"><Wished {...wish}/></div>{/if}{/snippet}
{#if onclick}<button class="doing" {onclick}>{@render inside()}</button>{:else}<div class="doing" class:hold={asks} role="status">{@render inside()}</div>{/if}
<style>
 .doing{display:block;width:100%;box-sizing:border-box;text-align:left;background:var(--cream);border:0!important;border-radius:18px!important;padding:14px 0 0!important;overflow:hidden;color:var(--ink);line-height:1.55;box-shadow:none!important;font-weight:400}
 span{display:block;margin:0 66px 0 16px;font-size:var(--size-text)}.name{display:flex;align-items:center;gap:3px;color:var(--main);font-weight:700;font-size:var(--size-head)}.name svg{width:18px}.when{color:var(--sub)}.late{color:var(--notice-ink);font-weight:700}
 .land{display:block;position:relative;container-type:inline-size;margin:14px 0 -2px;--dino:62px}.land svg{display:block;width:100%}.walker{position:absolute;bottom:33%;transform:translateX(-50%)}
 .tell{position:absolute;bottom:calc(33% + 27px);left:calc(var(--at) + 34px);padding:8px 13px;border-radius:16px;background:var(--white);color:var(--ink);font-style:normal;font-weight:700;font-size:var(--size-text);line-height:1.5;white-space:nowrap}.tell.left{left:auto;right:calc(100% - var(--at) + 34px)}
 .tell:before{content:'';position:absolute;right:100%;bottom:10px;border:6px solid transparent;border-right:10px solid var(--white);border-left:0}.tell.left:before{right:auto;left:100%;border-right:0;border-left:10px solid var(--white)}
 @container(max-width:345px){.tell{padding:7px 8px;font-size:var(--size-small)}}@container(max-width:300px){.tell{left:calc(var(--at) + 29px);padding:7px 4px}.walker{--dino:56px}.tell.left{right:calc(100% - var(--at) + 29px)}}
 /* On the narrowest card a character in the middle leaves no room for the whole line beside it. */
 @container(max-width:285px){.tell.fold{width:min-content;word-break:keep-all;white-space:normal;padding:5px 8px}}
 .asks{position:relative;margin:11px 12px 20px;padding:11px 13px;border-radius:16px;background:var(--white);line-height:1.6}.asks:after{content:'';position:absolute;top:100%;left:calc(var(--at) - 8px);border:8px solid transparent;border-top:10px solid var(--white);border-bottom:0}
 .wish{padding:0 12px 12px;background:var(--hill)}
 ol{display:grid;grid-template-columns:repeat(var(--n),1fr);margin:0;padding:1px 0 14px;list-style:none;background:var(--hill);text-align:center}li{padding:0 4px;font-size:var(--size-small);font-weight:700;line-height:1.5;text-wrap:balance}.next{font-weight:400}
 @media(prefers-reduced-motion:no-preference){.beat{animation:beat 1.4s ease-in-out infinite}@keyframes beat{50%{opacity:.45}}}
</style>
