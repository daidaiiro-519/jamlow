<script lang="ts">
 // The stage for one work: the last things said play by themselves, then whatever comes next. Two who talk face each other, those who spoke before go on playing, and all stop when the person sends the result back. Without a work the six take a break.
 import {fig} from './band'
 import {app} from './state.svelte'
 import {ids,members,type Look,type Member} from './session'
 import {names} from './signs'
 import {joyful,since,stopped,type Event,type Ticket} from './stage'
 import Producer from './Producer.svelte'
 let {work,events,who,press,self=$bindable()}:{work?:Ticket;events:Event[];who:Member|'';press:(m:Member)=>void;self:boolean}=$props()
 const keyOf=(x?:Event)=>x?[x.at,x.who,x.say].join():''
 // Where the play stands is kept by what was said, since old lines fall away while it goes on.
 // svelte-ignore state_referenced_locally
 let key=$state(keyOf(events[work?Math.max(0,events.length-3):0])),run=$state(true)
 const found=$derived(events.findIndex(x=>keyOf(x)===key)),n=$derived(found<0?events.length-1:found),now=$derived<Event|undefined>(events[n]),last=$derived(n>=events.length-1)
 const to=(i:number)=>key=keyOf(events[i]),step=(d:number)=>{run=false;to(Math.min(events.length-1,Math.max(0,n+d)))}
 $effect(()=>{if(!run||last&&work||!now)return;const t=setTimeout(()=>to((n+1)%events.length),now.who==='you'?Math.min(4200,2600+now.say.length*40):2600);return()=>clearTimeout(t)})
 const column=(m:Member)=>ids.indexOf(m)%3,line=(m:Member)=>ids.indexOf(m)<3?0:1
 const halt=$derived(stopped(events,n,work)),joy=$derived(!!work&&joyful(now,app.clock,work)),goes=$derived(!!work&&(!last||work.state==='play'||joy)&&!halt)
 const spoke=$derived.by(()=>{const s=new Set<Member>();for(const x of events.slice(0,n+1)){if(x.what==='差し戻し')s.clear();else if(x.who!=='you')s.add(x.who)}return s})
 /** What was said just before stays beside its answer. */
 const before=$derived.by(()=>{const p=events[n-1];return now&&p&&p.who!=='you'&&now.who!=='you'&&p.who!==now.who&&(p.to===now.who||now.to===p.who)?p:undefined})
 const said=(r:number)=>[before,now].filter((x):x is Event&{who:Member}=>!!x&&x.who!=='you'&&line(x.who)===r).sort((a,b)=>column(a.who)-column(b.who))
 function look(m:Member):Look{
  if(!work)return'hold'
  if(halt)return m===work.who?'sad':'hold'
  if(joy)return'play'
  if(now?.who===m)return now.look==='sad'?'sad':goes?'play':'hold'
  if(last&&work.who===m)return goes?'play':'hold'
  return now?.to===m?'hold':spoke.has(m)?goes?'play':'hold':'watch'}
 const other=(m:Member)=>!now||now.who==='you'?undefined:now.who===m?now.to:now.to===m||line(now.who)===line(m)?now.who:undefined
 const told=$derived(!work?'休憩中':!now?'やり取りは、まだありません':!last?`${run?'再生中':'一時停止中'}：${since(now.at,app.clock)}のやり取り`:work.state==='stop'?`更新なし（${since(now.at,app.clock)}のやり取り）`:`最新のやり取り（${since(now.at,app.clock)}）`)
</script>
<p class="when" class:old={!!work&&last&&work.state==='stop'}>{told}</p>
<div class="hall"><svg class="land" viewBox="0 0 360 400" preserveAspectRatio="none" aria-hidden="true"><path d="M0 120Q80 84 180 108T360 90V400H0Z" fill="var(--sand)"/><path d="M0 214Q90 186 190 204T360 190V400H0Z" fill="var(--hill)"/></svg>
 {#each [0,1] as r}{@const l=said(r)}<div class="zone">{#each l as x (keyOf(x))}<p class={`talk c${column(x.who)}`} class:half={l.length>1} class:old={x!==now} class:sad={x.look==='sad'} data-said={x.who} aria-label={`${members[x.who].name}：${x.say}`}>{x.say}</p>{/each}</div>
 <div class="six">{#each ids.slice(r*3,r*3+3) as m (m)}{@const p=members[m]}{@const o=other(m)}{@const s=look(m)}<button data-who={m} data-look={s} class:solo={now?.who===m} class:joy class:comp={s==='play'&&!joy&&now?.who!==m} class:turn={!!o&&column(o)<column(m)} aria-pressed={who===m} aria-label={`${p.name}、${p.role}、${p.part}`} onclick={()=>press(m)}><svg class="cone" viewBox="0 0 100 100" preserveAspectRatio="none" aria-hidden="true"><path d="M50 0L92 100H8Z" fill="var(--mascot-yellow)" opacity=".42"/></svg><i>{@html fig(m,s)}</i><span class="plate"><svg class="en" viewBox={`0 0 ${names[m][1].w} 112`} aria-hidden="true"><path d={names[m][1].d}/></svg><svg viewBox={`0 0 ${names[m][0].w} 100`} aria-hidden="true"><path d={names[m][0].d}/></svg><small>{p.part}</small></span></button>{/each}</div>{/each}
 <Producer words={now?.who==='you'&&now.what?{what:now.what,text:now.say}:undefined} stop={halt} moving={goes} reading={()=>run=false} bind:open={self}/></div>
{#if events.length>1}<div class="play1">{#if work}<button onclick={()=>{to(0);run=true}}>始めから見る</button><button disabled={!n} onclick={()=>step(-1)}>前へ</button>{/if}<button data-run onclick={()=>run=!run}>{run?'一時停止':'再生'}</button>{#if work}<button disabled={last} onclick={()=>step(1)}>次へ</button>{/if}</div>{/if}

<style common>
 .when{margin:0 2px 6px;text-align:center;font-weight:700;font-size:var(--size-text);line-height:1.5;color:var(--main)}.when.old{color:var(--notice-ink)}
 .hall{container:hall/inline-size;position:relative;overflow:hidden;border-radius:18px;background:var(--cream)}.hall .land{position:absolute;inset:0;width:100%;height:100%}
 .six{position:relative;display:grid;grid-template-columns:repeat(3,1fr);padding:0 6px 6px}
 .six button{position:relative;display:flex;flex-direction:column;justify-content:flex-end;min-width:0;min-height:0;padding:0!important;border:0!important;border-radius:14px!important;background:none!important;box-shadow:none!important;color:var(--ink);font-weight:400;line-height:1.35}
 .six button:before{content:'';position:absolute;left:0;right:0;bottom:84px;height:16px;background:var(--desk);border-bottom:5px solid var(--wood)}
 .cone{position:absolute;left:50%;top:0;width:118%;height:calc(100% - 84px);transform:translateX(-50%);opacity:0}.six .solo .cone{opacity:1}
 .six i{position:relative;z-index:1;display:block;width:min(100%,150px);margin:0 auto;transition:transform .25s}.six .solo i{transform:scale(1.08);transform-origin:50% 100%}.six .turn i{transform:scaleX(-1)}.six .solo.turn i{transform:scale(-1.08,1.08)}
 .six .comp .nt{display:none}.six .comp .bd g{animation-duration:2.4s!important}.six .joy .bd{animation:leap .7s ease-in-out infinite}.six .joy:nth-child(even) .bd{animation-delay:-.35s}@keyframes leap{45%{transform:translateY(-12px)}}
 .plate{position:relative;z-index:2;display:block;box-sizing:border-box;flex:none;width:94%;max-width:190px;height:72px;margin:9px auto 3px;padding:6px 3px 0;border:2px solid var(--wood);border-radius:5px 7px 4px 8px;background:var(--hair);text-align:center;color:var(--cream)}
 .plate:before,.plate:after{content:'';position:absolute;top:-12px;left:14%;width:3px;height:12px;background:var(--wood)}.plate:after{left:auto;right:14%}
 .plate svg{display:block;height:20px;max-width:96%;margin:0 auto;fill:var(--cream)}.plate .en{height:17px;fill:var(--mascot-yellow)}.plate small{display:block;font-size:var(--size-note);line-height:1.5;font-weight:700;white-space:nowrap}.six [aria-pressed=true] .plate{background:var(--main);border-color:var(--main)}
 .zone{position:relative;z-index:3;display:flex;align-items:flex-end;justify-content:space-between;gap:10px;box-sizing:border-box;height:74px;padding:8px 8px 10px}
 .talk{position:relative;box-sizing:border-box;max-width:82%;margin:0;padding:6px 12px;border:2px solid var(--main);border-radius:15px;background:var(--white);color:var(--ink);font-weight:700;font-size:var(--size-head);line-height:1.4;text-align:center;word-break:auto-phrase;text-wrap:balance;overflow-wrap:anywhere;animation:say .3s}@keyframes say{from{opacity:0;transform:translateY(8px)}}
 .talk.half{max-width:calc(50% - 5px)}.talk.old{border-color:var(--outline);color:var(--sub);animation:none}.talk.sad{background:var(--sky);border-color:var(--sky-ink)}.talk.c1:not(.half){margin:0 auto}.talk.c2:not(.half){margin-left:auto}
 .talk:after{content:'';position:absolute;bottom:-7px;left:calc(50% - 6px);width:10px;height:10px;transform:rotate(45deg);background:inherit;border:solid;border-color:inherit;border-width:0 2px 2px 0}.talk.c0:after{left:44px}.talk.c2:after{left:auto;right:44px}.talk.half.c1:first-child:after{left:auto;right:20px}.talk.half.c1:last-child:after{left:20px}
 .play1{display:flex;justify-content:center;gap:6px;margin:10px 0 0}.play1 button{flex:0 1 auto;width:auto;min-height:44px;margin:0;padding:0 clamp(6px,2.4vw,16px)!important;font-size:var(--size-text);white-space:nowrap}
 @container hall (max-width:340px){.zone{height:92px}.talk{padding:5px 8px;font-size:var(--size-body)}}
 @media(prefers-reduced-motion:reduce){.talk,.six .joy .bd{animation:none}.six i{transition:none}}
</style>
