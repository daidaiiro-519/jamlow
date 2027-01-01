<script lang="ts">
 // The product goal with how far it has got. Home shows it as a way in (`onclick`).
 // On the goal's own screen the picture itself names the conditions, so nothing below has to say them again, and a drafted change is marked in the goal's text.
 import Dino from './Dino.svelte'
 import {phrases,labels} from './phrases'
 import {longer} from './land'
 import {app} from './state.svelte'
 import {split,sortOf,added,type Goal} from './goal'
 let {goal,met:real,onclick,since='',steps:named,tag='',label='',of='プロダクトゴール',bare=false,names}:{names?:string[];bare?:boolean;label?:string;of?:string;tag?:string;since?:string;goal:Goal;met:boolean[];onclick?:()=>void;steps?:{name:string;count:string}[]}=$props()
 // A wider card draws the way longer, not larger (land.ts), and has room for the names under their stops.
 let width=$state(0), W=$derived(longer(width)), FLAG=$derived(W-28), big=$derived(app.wide||W>360)
 // Conditions that are only proposed stand at the end of the way, dashed, until the person takes them.
 let neu=$derived(named&&sortOf(goal)==='add'?added(goal):[]), met=$derived(goal.done?real.map(()=>true):[...real,...neu.map(()=>false)]), steps=$derived(named&&[...named,...neu.map(c=>({name:c.name,count:''}))]), solid=$derived(real.length)
 let order=$derived(steps||names?met.map((ok,i)=>({ok,i})).sort((a,b)=>Number(b.ok)-Number(a.ok)):[])
 let headed=$derived(!!onclick&&!label), n=$derived(met.filter(Boolean).length), x=(i:number)=>steps||names?W*(i+.5)/met.length:met.length>1?64+(W-128)/(met.length-1)*i:W/2
 // The character stands where the achieved part ends, and shows what comes next: talk, work, the person's judgement, or a celebration.
 // Once the goal is achieved the way goes on to the flag, and the character stands right beside it at every width.
 // The person judged it achieved, so no condition is left open in the picture.
 let here=$derived(n?Math.min(x(n-1),names?W:W-44):W>360&&met.length?Math.max(31,x(0)-20):50), work=$derived(goal.done?4:!n?0:n===met.length?3:1), parts=$derived(steps&&goal.next&&!goal.next.fresh&&goal.next.text!==goal.text?split(goal.text,goal.next.text):null), was=$derived(parts?goal.text.slice(parts[0].length,goal.text.length-parts[2].length):'')
</script>
{#snippet inside()}{#if !headed||label||goal.done}<span class="name">{label||(goal.done?'達成したゴール':of)}{#if onclick}<svg viewBox="0 0 24 24" aria-hidden="true"><path d="M9 5l7 7-7 7" fill="none" stroke="currentColor" stroke-width="2.800" stroke-linecap="round" stroke-linejoin="round"/></svg>{/if}</span>{/if}
 {#if !steps}<span class="far" class:name={headed}>達成条件 {met.length}件中{n}件を達成{#if headed}<svg viewBox="0 0 24 24" aria-hidden="true"><path d="M9 5l7 7-7 7" fill="none" stroke="currentColor" stroke-width="2.800" stroke-linecap="round" stroke-linejoin="round"/></svg>{/if}</span>{#if tag}<span class="new">{tag}</span>{/if}{/if}<b>{#if parts}{parts[0]}{#if was}<del>{was}</del>{/if}{#if parts[1]}<ins>{parts[1]}</ins>{/if}{parts[2]}{:else}{goal.text}{/if}</b>{#if since}<span class="since">{since}に採用</span>{/if}
 <i class="land" class:big={W>360} bind:clientWidth={width}><svg class="hill" viewBox="0 0 {W} 92" aria-hidden="true"><g transform="scale({W/360} 1)"><path d="M0 58Q80 36 180 52T360 42V82H0Z" fill="var(--sand)"/><path d="M0 74Q90 58 190 70T360 64V92H0Z" fill="var(--hill)"/></g>
  {#if goal.done}<path d={`M${x(0)} 70H${FLAG}`} stroke="var(--main)" stroke-width="7" stroke-linecap="round"/>{:else if met.length>1}<path d={`M${x(0)} 70H${x(solid-1)}`} stroke="var(--white)" stroke-width="7" stroke-linecap="round"/>{#if n>1}<path d={`M${x(0)} 70H${x(n-1)}`} stroke="var(--main)" stroke-width="7" stroke-linecap="round"/>{/if}{/if}{#if neu.length}<path d={`M${x(solid-1)} 70H${x(met.length-1)}`} stroke="var(--notice)" stroke-width="3" stroke-dasharray="5 6"/>{/if}
  {#each met as _,i}<circle cx={x(i)} cy="70" r="11" fill={i<n?'var(--main)':'var(--white)'} stroke={i<n?'var(--main)':'var(--notice)'} stroke-width="3" stroke-dasharray={i<solid?undefined:'4 4'}/>{#if i<n}<path d={`M${x(i)-5.500} 70l4 4 7.500-8`} fill="none" stroke="var(--white)" stroke-width="3" stroke-linecap="round" stroke-linejoin="round"/>{/if}{/each}
  {#if goal.done}<g class="flag"><path d="M{FLAG} 70V6" stroke="var(--hair)" stroke-width="4" stroke-linecap="round"/><path d="M{FLAG} 5L{FLAG+24} 14L{FLAG} 24Z" fill="var(--notice)"/></g>{/if}</svg><i class="walker" style:left={goal.done?`calc(${FLAG/W*100}% - 31px)`:`${here/W*100}%`}><Dino s={work} still={!!goal.done&&!!label}/></i></i>{#if names}<ol class:many={!big&&names.length>4} class:four={names.length===4} class:under={big} class:rows={big&&width/names.length<90} style:--n={names.length}>{#each order as o}<li aria-label={`${o.ok?'達成':'未達成'}：${names[o.i]}`}><strong>{#if big}{#each labels(names[o.i]) as f}<em>{f}</em>{/each}{:else}{names[o.i]}{/if}</strong></li>{/each}</ol>{/if}
 {#if steps&&!bare}<ol class:many={!big&&steps.length>4} class:four={steps.length===4} class:under={big} class:rows={big&&width/steps.length<90} style:--n={steps.length}>{#each order as o}<li aria-label={`${o.i>=solid?'追加案':o.ok?'達成':'未達成'}：${steps[o.i].name}`}><strong>{#each (big?labels:phrases)(steps[o.i].name) as f}<em>{f}</em>{/each}</strong>{#if o.i>=solid}<i>追加案</i>{:else}{#if steps[o.i].count}<small>{steps[o.i].count}</small>{/if}{/if}</li>{/each}</ol>{/if}{/snippet}
{#if onclick}<button class="goal" {onclick}>{@render inside()}</button>{:else}<div class="goal">{@render inside()}</div>{/if}
<style>
 .goal{display:block;width:100%;text-align:left;background:none!important;border:0!important;border-radius:18px!important;padding:14px 0 0!important;color:var(--ink);line-height:1.55;box-shadow:none!important}
 span{display:block;margin:0 66px 0 16px;font-size:var(--size-text);font-weight:400}.name{color:var(--main);font-weight:700;font-size:var(--size-body);display:flex;align-items:center;gap:3px}.name svg{width:18px}
 .far.name~b{margin-top:20px}.far.name{min-height:24px}
 .new{display:table;margin:6px 0 0 16px;font:700 var(--size-note)/1.6 sans-serif;color:var(--white);background:var(--notice);border-radius:10px;padding:2px 9px}
 .since{margin-top:4px;color:var(--sub)}
 b{display:block;margin:10px 16px 0;font-size:var(--size-head);line-height:1.6;color:var(--ink)!important}.hill{display:block;width:100%}.land{display:block;position:relative;margin-top:2px;--dino:58px}.land:not(:last-child){margin-bottom:-2px}.walker{position:absolute;bottom:33%;transform:translateX(-50%)}
 del{color:var(--sub);font-weight:400;margin-right:4px}ins{text-decoration:none;color:var(--white);background:var(--notice);border-radius:7px;padding:1px 6px;margin-right:3px}
 ol{display:grid;grid-template-columns:repeat(var(--n),1fr);margin:0;padding:1px 0 14px;list-style:none;background:var(--hill);text-align:center}ol.many{grid-template-columns:1fr;text-align:left}li{padding:0 4px}em{font-style:normal;display:inline-block}.many li{padding:4px 16px}
 .four strong{font-size:var(--size-small)}li i{display:table;margin:3px auto 0;font:700 var(--size-note)/1.6 sans-serif;color:var(--white);background:var(--notice);border-radius:8px;padding:0 8px}.many li i{margin-left:0}
 .big{--dino:66px}.under{gap:0;padding:0 0 12px}.under li{box-sizing:border-box;margin:0 4px;padding:6px 2px 7px;border-radius:10px;background:var(--glass)}.under strong{font-size:var(--size-small);line-height:1.45}.under em{max-width:100%;overflow-wrap:anywhere}
 .rows{grid-template-columns:repeat(auto-fill,minmax(150px,1fr));row-gap:8px;padding:4px 8px 12px}.rows li{padding:6px}
 @media(prefers-reduced-motion:no-preference){.flag{animation:flag .5s .15s both}@keyframes flag{from{transform:translateY(-22px);opacity:0}}}
 strong{display:block;font-size:var(--size-small);line-height:1.5;text-wrap:balance}small{display:block;word-break:keep-all;font-size:var(--size-small);color:var(--ink);margin-top:2px}
</style>
