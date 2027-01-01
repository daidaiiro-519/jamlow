<script lang="ts">
 // The person at the front of the session, behind the desk: their newest words beside them, and, where they press themselves, the name and the picture shown there.
 import {untrack} from 'svelte'
 import {people} from './people'
 import {app} from './state.svelte'
 import {clear,iconOf,nameOf} from './person'
 import {producer} from './signs'
 import type {Said} from './stage'
 // `reading` is told when the whole text is opened and when it is closed, so that the play waits for it.
 let {words,stop,moving,reading,open=$bindable()}:{words?:{what:Said;text:string};stop:boolean;moving:boolean;reading:(whole:boolean)=>void;open:boolean}=$props()
 const icon=$derived(iconOf(app.me)),name=$derived(nameOf(app.me)),long=$derived(words?.text.trim()??'')
 let whole=$state(false),through=$state<{[src:string]:boolean}>({}),line=$state<HTMLElement>(),wide=$state(0),cut=$state(false)
 $effect(()=>{const s=icon;if(s&&!(s in through))clear(s).then(v=>through={...through,[s]:v})})
 // Other words, or none: nothing is left to read, so the play goes on.
 $effect(()=>{long;whole=false;untrack(()=>reading(false))})
 $effect(()=>{long;wide;if(line&&!whole)cut=line.scrollHeight>line.clientHeight+2})
</script>
<div class="front" class:stop class:moving>
 <button class="self" data-me aria-expanded={open} aria-label={`${name}の名前とアイコンを変更`} onclick={()=>open=!open}>{#if icon&&through[icon]}<img src={icon} alt="">{:else}<svg viewBox="-27 -58 54 58" aria-hidden="true">{#if icon}<path d="M-25 0Q-25-17-7-18H7Q25-17 25 0Z" fill="var(--cloth)"/><clipPath id="round1"><circle cy="-35" r="20"/></clipPath><image href={icon} x="-20" y="-55" width="40" height="40" clip-path="url(#round1)" preserveAspectRatio="xMidYMid slice"/><circle cy="-35" r="20" fill="none" stroke="var(--cream)" stroke-width="2.500"/>{:else}{@html people[0]}{/if}</svg>{/if}</button>
 <div class="side1">{#if words}<div class="mine"><small>{name}（{words.what}）</small><p bind:this={line} bind:clientWidth={wide} class:whole>{long}</p>{#if cut}<button class="more2" aria-expanded={whole} onclick={()=>{whole=!whole;reading(whole)}}>{whole?'3行で表示':'全文を表示'}</button>{/if}</div>{:else}<div class="sign1"><b>{name}</b><svg viewBox={`0 0 ${producer.w} 100`} role="img" aria-label="プロデューサー"><path d={producer.d}/></svg><span><i>曲を選び、</i><i>音を聴いて、</i><i>世に出す</i></span></div>{/if}</div>
 <div class="mixer" aria-hidden="true"><svg viewBox="0 0 320 54" preserveAspectRatio="none"><path d="M8 0H312L320 54H0Z" fill="var(--wood)"/><path d="M17 5H303L309 49H11Z" fill="var(--mascot-ink)"/></svg><span>{#each [3,12,6,15,8,2,10,5,13,4,11,7] as y,n}<i style={`--y:${y}px;--d:${(-n*.37).toFixed(2)}s`}></i>{/each}</span><b></b></div>
</div>

<style>
 .front{position:relative;z-index:2;display:grid;grid-template-columns:minmax(92px,118px) 1fr;gap:0 10px;align-items:end;max-width:560px;margin:0 auto;padding:4px 8px 0}
 .self{display:block;min-height:44px;padding:0;border:0;border-radius:14px;background:none;box-shadow:none;cursor:pointer}.self:hover,.self:active{background:none}.self:focus-visible{outline:2px solid var(--focus)}.self>*{display:block;width:100%;margin-bottom:-4px}.self svg{overflow:visible}
 .side1{align-self:center;display:grid;align-items:center;min-width:0;min-height:128px;box-sizing:border-box;padding-bottom:8px}
 .mine{position:relative;padding:6px 12px 7px;border:2px solid var(--main);border-radius:15px;background:var(--white);color:var(--ink)}.mine:before{content:'';position:absolute;left:-7px;bottom:24px;width:10px;height:10px;transform:rotate(45deg);background:inherit;border:solid var(--main);border-width:0 0 2px 2px}.mine small{display:block;font-size:var(--size-note);line-height:1.4;color:var(--sub)}
 .mine p{margin:0;font-size:var(--size-body);font-weight:700;line-height:1.5;white-space:pre-line;overflow-wrap:anywhere;word-break:auto-phrase;display:-webkit-box;-webkit-box-orient:vertical;-webkit-line-clamp:3;line-clamp:3;overflow:hidden}.mine p.whole{display:block}
 .more2{min-height:44px;margin-top:6px;padding:0 12px;border:1px solid var(--outline);border-radius:12px;background:var(--white);color:var(--main);font:700 var(--size-text)/1.4 sans-serif;cursor:pointer}
 .sign1{box-sizing:border-box;padding:7px 8px 8px;border:2px solid var(--wood);border-radius:5px 7px 4px 8px;background:var(--hair);text-align:center;color:var(--cream)}.sign1 b{display:block;color:var(--cream);font-size:var(--size-head);line-height:1.35;overflow-wrap:anywhere}.sign1 svg{display:block;height:22px;max-width:100%;margin:2px auto 0;fill:var(--mascot-yellow)}.sign1 span{display:block;margin-top:4px;font-size:var(--size-text);line-height:1.4}.sign1 i{display:inline-block;font-style:normal}
 .mixer{position:relative;grid-column:1/-1;height:54px;margin:0 -2px}.mixer>svg{display:block;width:100%;height:100%}.mixer>span{position:absolute;inset:10px 64px 9px 24px;display:flex;justify-content:space-between}
 .mixer i{position:relative;width:3px;height:100%;border-radius:2px;background:var(--wire)}.mixer i:after{content:'';position:absolute;left:-5px;top:0;width:13px;height:9px;border-radius:3px;background:var(--mascot-yellow);transform:translateY(var(--y));transition:transform .4s}
 .moving .mixer i:after{animation:level 1.6s ease-in-out var(--d) infinite alternate}@keyframes level{from{transform:translateY(var(--y))}to{transform:translateY(calc(22px - var(--y)))}}
 .mixer>b{position:absolute;right:26px;top:16px;width:22px;height:22px;border-radius:50%;background:var(--wire);box-shadow:0 0 0 3px var(--wood)}.moving .mixer>b{background:var(--mascot)}.stop .mixer i:after{transform:translateY(26px)}.stop .mixer>b{background:var(--flame);box-shadow:0 0 0 3px var(--wood),0 0 12px 4px var(--flame)}
 @media(prefers-reduced-motion:reduce){.moving .mixer i:after{animation:none}}
</style>
