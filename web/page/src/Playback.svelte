<script lang="ts">
 // プレイバック: the six tell one after the other how yesterday's works went, by themselves, then what is done otherwise from today on. What became of the last change comes first.
 import {tick} from 'svelte'
 import {fig} from './band'
 import {app} from './state.svelte'
 import {cancelNext} from './act.svelte'
 import {ids,members,type Look,type Member} from './session'
 import {names} from './signs'
 import {KINDS,UNITS,count,mean,talksOf} from './playback'
 let {p}:{p:NonNullable<typeof app.playback>}=$props()
 const tried=$derived(p.tried),tries=$derived((tried?.tries??[]).filter(t=>p.items.includes(t.id))),next=$derived(p.next),N=$derived(tries.length+p.say.length+(next?1:0))
 const works=$derived(app.entries.filter(e=>p.items.includes(e.id))),talk=(x:{data?:unknown})=>x.data?talksOf(works,x as typeof p.say[number]).map(l=>`会話：${l.map(s=>`「${s}」`).join('')}`):[]
 let n=$state(0),run=$state(true),all=$state(false)
 const now=$derived(n<tries.length?{step:'tried' as const,who:tried!.who as Member,kind:tries[n].ok?'good':'bad',say:tries[n].say}:n<tries.length+p.say.length?{step:'say' as const,...p.say[n-tries.length],who:p.say[n-tries.length].who as Member}:{step:'next' as const,who:next!.who as Member,kind:'good',say:next!.say})
 // The other way to read it begins at its head, not where the button was.
 let root:HTMLElement;const top=()=>void tick().then(()=>root.scrollIntoView({block:'start'}))
 const title=(id:string)=>app.v.titleOf(id),last=$derived(n>=N-1),rest=$derived(tried?.tries?.filter(t=>!tries.includes(t))??[])
 $effect(()=>{if(!run||all||last)return;const t=setTimeout(()=>n++,now.step==='say'?Math.min(8000,3200+45*Math.max(0,[now.say,...now.data.map(d=>d.label??''),...talk(now)].join('').length-40)):5000);return()=>clearTimeout(t)})
 const look=(m:Member):Look=>m!==now.who?'watch':now.kind==='bad'?'sad':now.kind==='see'?'hold':'play'
 const toggle=()=>{if(last){n=0;run=true}else run=!run},jump=(m:Member)=>{const i=p.say.findIndex(x=>x.who===m);if(i>=0){n=tries.length+i;run=false}}
 const head=$derived(now.step==='tried'?'前に引き継いだ内容の結果':now.step==='next'?'次に変えること':`${p.day}の${p.items.length}件`)
</script>
{#snippet word(x:{who:Member;kind:string;say:string;data?:{label?:string}[]})}<div class="heard" data-kind={x.kind} data-who={x.who}><i>{@html fig(x.who,x.kind==='bad'?'sad':x.kind==='see'?'hold':'play')}</i><div><span class={`felt ${x.kind}`}>{KINDS[x.kind]}</span><small>{members[x.who].name}</small><p>{x.say}</p>{#if x.data}<ul>{#each x.data as d, i (i)}<li>{d.label}</li>{/each}{#each talk(x) as s, i (i)}<li data-talk>{s}</li>{/each}</ul>{/if}</div></div>{/snippet}
{#snippet hand()}{#if next}<div class="heard" data-next><i>{@html fig(next.who as Member,next.off?'watch':'play')}</i><div><small>{next.off?'取り消した内容。次の作業には届きません':`${members[next.who as Member].name}に引き継ぎ、次の作業から3件で試します`}</small><p class:off={next.off}>{next.say}</p><ul><li>{UNITS[next.measure][0]}：今の平均 {count(next.base,next.measure)}</li></ul></div></div>{#if !next.off}<button class="text undo" data-hold={!!app.sending||undefined} onclick={cancelNext}>{app.sending==='playback'?'保存中':'取り消す'}</button>{/if}{/if}{/snippet}
{#snippet table(upto:number)}{#if tried}<table class="before"><thead><tr><th>{UNITS[tried.measure][0]}</th><th>できたか</th><th>数値</th></tr></thead><tbody><tr><td>引き継ぐ前の平均</td><td></td><td>{count(tried.base,tried.measure)}</td></tr>{#each [...rest,...tries.slice(0,upto)] as t (t.id)}<tr><td>{title(t.id)}</td><td>{t.ok?'できた':'できなかった'}</td><td>{t.n===undefined?'データなし':count(t.n,tried.measure)}</td></tr>{/each}{#if tried.how&&upto>=tries.length}<tr class="sum1"><td>引き継いだ後の平均</td><td></td><td>{mean(tried)}</td></tr>{/if}</tbody></table>{#if tried.how&&upto>=tries.length}<p class="how">{tried.how==='improve'?'効果があったので、採用を判断する改善案にします。':'効果を数値で確認できないので、終了します。'}</p>{/if}{/if}{/snippet}
<div class="playback" bind:this={root} data-step={all?'all':now.step}>
 {#if all}
  <div class="nx"><p role="heading" aria-level="1">プレイバック<b>{p.day}の{p.items.length}件</b></p><button data-run onclick={()=>{all=false;n=0;run=true;top()}}>順に見る</button></div>
  {#if tries.length}<h2>{tried!.say}</h2>{@render table(tries.length)}{/if}
  {#each p.say as x (x.who)}{@render word({...x,who:x.who as Member})}{/each}
  {#if next}<h2>次に変えること</h2>{@render hand()}{/if}
 {:else}
  <div class="nx"><p role="heading" aria-level="1">プレイバック {n+1} / {N}<b>{head}</b></p><button data-run onclick={toggle}>{last?'もう一度':run?'一時停止':'再生'}</button></div>
  <div class="hall"><svg class="land" viewBox="0 0 360 400" preserveAspectRatio="none" aria-hidden="true"><path d="M0 120Q80 84 180 108T360 90V400H0Z" fill="var(--sand)"/><path d="M0 214Q90 186 190 204T360 190V400H0Z" fill="var(--hill)"/></svg>
   <div class="six">{#each ids as m (m)}{@const s=look(m)}<button data-who={m} data-look={s} class:solo={m===now.who&&s!=='sad'} aria-pressed={m===now.who} aria-label={`${members[m].name}の感想`} onclick={()=>jump(m)}><svg class="cone" viewBox="0 0 100 100" preserveAspectRatio="none" aria-hidden="true"><path d="M50 0L92 100H8Z" fill="var(--mascot-yellow)" opacity=".42"/></svg><i>{@html fig(m,s)}</i><span class="plate"><svg class="en" viewBox={`0 0 ${names[m][1].w} 112`} aria-hidden="true"><path d={names[m][1].d}/></svg><svg viewBox={`0 0 ${names[m][0].w} 100`} aria-hidden="true"><path d={names[m][0].d}/></svg><small>{members[m].part}</small></span></button>{/each}</div></div>
  <div aria-live="polite">{#if now.step==='tried'}<div class="heard" data-kind={now.kind} data-who={now.who}><i>{@html fig(now.who,look(now.who))}</i><div><span class={`felt ${now.kind}`}>{now.kind==='good'?'できた':'できなかった'}</span><small>{title(tries[n].id)}</small><p>{now.say}</p><ul><li>引き継いだ内容：{tried!.say}</li></ul></div></div>{@render table(n+1)}
  {:else if now.step==='say'}{@render word(now)}{:else}{@render hand()}{/if}</div>
  <button class="text" onclick={()=>{all=true;top()}}>まとめて読む</button>
 {/if}
</div>

<style>
 .playback{margin-top:14px;scroll-margin-top:80px}.nx{display:flex;align-items:center;gap:10px;margin:0 0 10px}.nx p{flex:1;min-width:0;margin:0;font-size:var(--size-text);line-height:1.5}.nx b{display:block;font-size:var(--size-head);line-height:1.4;color:var(--main);word-break:auto-phrase}.nx button{flex:none;width:auto;min-height:44px;margin:0;padding:0 16px}
 .playback .six{padding-top:14px;row-gap:10px}h2{margin:18px 2px 8px;font-size:var(--size-head);line-height:1.5;color:var(--main);word-break:auto-phrase}
 .heard{display:grid;grid-template-columns:76px minmax(0,1fr);gap:12px;align-items:center;margin-top:10px;padding:12px 14px;border:1px solid var(--line);border-radius:18px;background:var(--white)}.heard i{display:block}
 .heard>div{line-height:1.5}.heard p{margin:4px 0 0;font-weight:700;font-size:var(--size-head);line-height:1.5;word-break:auto-phrase;overflow-wrap:anywhere}.heard p.off{text-decoration:line-through;color:var(--sub)}.heard small{font-size:var(--size-text);line-height:1.5;color:var(--sub);word-break:auto-phrase}
 .heard ul{margin:5px 0 0;padding:0;list-style:none;font-size:var(--size-text);line-height:1.5;color:var(--sub);word-break:auto-phrase;overflow-wrap:anywhere}.heard li+li{margin-top:3px}
 .felt{display:inline-block;margin-right:8px;padding:1px 10px;border-radius:12px;font-weight:700;font-size:var(--size-note);line-height:1.6;background:var(--mint);color:var(--ink)}.felt.bad{background:var(--sky)}.felt.see{background:var(--sand)}
 .text{display:block;width:auto;min-height:44px;margin:8px 0 0 auto;padding:0 16px}
 .before{width:100%;margin-top:12px;border-collapse:collapse;font-size:var(--size-text);line-height:1.5}.before th,.before td{padding:7px 4px;border-bottom:1px solid var(--line);text-align:left;word-break:auto-phrase;overflow-wrap:anywhere}.before th{color:var(--sub)}.before :is(th,td):nth-child(2){white-space:nowrap}.before :is(th,td):last-child{text-align:right;white-space:nowrap}.sum1 td{font-weight:700}.how{margin:10px 2px 0;font-size:var(--size-text);line-height:1.6}
 @media(min-width:760px){.playback .six{grid-template-columns:repeat(6,1fr)}}
</style>
