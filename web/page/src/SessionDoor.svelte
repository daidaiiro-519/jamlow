<script lang="ts">
 // The way into the session: a cloud in the picture of the statuses that says how much work goes on and how much waits for the person, with up to three of those at work on it.
 import {fig} from './band'
 import {playing} from './moves'
 import {acts} from './statuses'
 import {count,sessionName,type Work} from './session'
 // `up` lifts it off the character that stands below it.
 let {works,up,open}:{works:Work[];up:boolean;open:()=>void}=$props()
 // What goes on, or else what waits, or else what has stopped; and what the person has to do.
 const on=$derived(acts.toReversed().toSorted((a,b)=>+(b.act==='play')-+(a.act==='play')).find(a=>a.act!=='you'&&count(works,a.act))),yours=$derived(count(works,'you')),says=$derived(on&&`${on.name} ${count(works,on.act)}件`)
 const who=$derived([...new Set([...works.filter(w=>w.act==='play'),...works.filter(w=>w.act==='you')].map(w=>w.who))].slice(0,3))
 playing()
</script>
<div class="door" class:up><button onclick={open} aria-label={`${sessionName()}のセッション、${[says,yours&&`操作待ち ${yours}件`].filter(Boolean).join('、')||'作業なし'}`}><i>{#each who as m (m)}{@html fig(m,works.some(w=>w.who===m&&w.act==='play')?'play':'hold')}{/each}</i><svg class="cloud" viewBox="3 -1 200 78" preserveAspectRatio="none" aria-hidden="true"><path d="M30 74Q5 74 5 54Q5 37 22 34Q22 14 44 13Q53 3 70 7Q84-1 99 7Q121 1 133 15Q153 10 162 26Q182 23 188 38Q201 42 201 56Q201 74 180 74Z"/></svg><em>{#if on}<u class:you={on.act==='stop'}>{says}</u>{/if}{#if yours}<u class="you">操作待ち {yours}件</u>{/if}{#if !on&&!yours}<u>作業なし</u>{/if}</em></button></div>

<style common>
 .door{position:absolute;z-index:4;right:9px;top:38px;width:min(124px,calc(100% - 218px));min-width:104px;height:104px;pointer-events:none}.door.up{top:-22px}
 .door button{position:absolute;inset:24px 0 0;width:100%;min-height:0;padding:0!important;border:0!important;border-radius:27px!important;background:none!important;box-shadow:none!important;pointer-events:auto}
 .door .cloud{position:absolute;inset:auto 0 0;width:100%;height:54px;overflow:visible}.door .cloud path{fill:var(--white);stroke:var(--main);stroke-width:2.5;vector-effect:non-scaling-stroke;stroke-linejoin:round}
 .door i{position:absolute;right:6px;bottom:44px;display:flex}.door i :global(svg){flex:none;width:38px}
 .door em{position:absolute;inset:auto 0 5px;min-height:34px;display:flex;flex-direction:column;justify-content:center;font-style:normal}
 .door em u{display:block;width:auto;height:auto;margin:0;border-radius:0;background:none;box-shadow:none;white-space:nowrap;text-decoration:none;font:700 var(--size-note)/1.35 sans-serif;color:var(--main)}.door em .you{color:var(--notice-ink)}
 @media(max-width:359px){.door i :global(svg:nth-child(n+2)){display:none}}
</style>
