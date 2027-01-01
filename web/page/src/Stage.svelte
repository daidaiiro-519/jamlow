<script lang="ts">
 // The stage for one work, named on the sign over it with who works on it: the last things said play by themselves, then whatever comes next, then the next work. Two who talk face each other, those who spoke before go on playing, and all stop when the person sends the result back. Without a work the six take a break.
 import {untrack} from 'svelte'
 import {fig} from './band'
 import {app} from './state.svelte'
 import {ids,members,type Look,type Member} from './session'
 import {names} from './signs'
 import {joyful,since,startOf,stopped,type Event,type Ticket} from './stage'
 import Producer from './Producer.svelte'
 let {work,events,sign,next,who,press,self=$bindable()}:{work?:Ticket;events:Event[];sign:{id:string;title:string;says:string}[];next?:()=>void;who:Member|'';press:(m:Member)=>void;self:boolean}=$props()
 const keyOf=(x?:Event)=>x?[x.at,x.who,x.say].join():''
 // A work that stopped is silent: old lines played again would look like work.
 const heard=$derived(work?.state==='stop'?[]:events)
 // Where the play stands is kept by what was said, since old lines fall away while it goes on.
 const first=()=>keyOf(heard[work?startOf(heard):0])
 let key=$state(untrack(first)),run=$state(true)
 // Another work starts from its own last three. The six stay as they are, so that whoever is on one of them with the keyboard keeps their place.
 const id=$derived(work?.id)
 $effect.pre(()=>{id;untrack(()=>{key=first();run=true})})
 const found=$derived(heard.findIndex(x=>keyOf(x)===key)),n=$derived(found<0?heard.length-1:found),now=$derived<Event|undefined>(heard[n]),last=$derived(n>=heard.length-1)
 // The newest line stays a while, then the next work takes the stage. Two works after each other of which nothing was said have the same key: the work itself counts too.
 const wait=$derived(last?4500:now?.who==='you'?Math.min(4200,2600+now.say.length*40):2600+Math.max(0,(now?.say.length??0)-16)*130),more=$derived(!last||!!next&&!self)
 $effect(()=>{key;id;if(!run||!more)return;const t=setTimeout(()=>last?next?.():key=keyOf(heard[n+1]),wait);return()=>clearTimeout(t)})
 const column=(m:Member)=>ids.indexOf(m)%3,line=(m:Member)=>ids.indexOf(m)<3?0:1
 const halt=$derived(stopped(heard,n,work)),joy=$derived(!!work&&joyful(now,app.clock,work)),goes=$derived(!!work&&(!last||work.state==='play'||joy)&&!halt)
 const spoke=$derived.by(()=>{const s=new Set<Member>();for(const x of heard.slice(0,n+1)){if(x.what==='差し戻し')s.clear();else if(x.who!=='you')s.add(x.who)}return s})
 /** What was said just before stays beside its answer. */
 const long=(x?:Event)=>!!x&&[...x.say].length>16
 /** A long line has its row for itself. */
 const before=$derived.by(()=>{const p=heard[n-1];return now&&p&&!((long(now)||long(p))&&p.who!=='you'&&now.who!=='you'&&line(p.who)===line(now.who))&&p.who!=='you'&&now.who!=='you'&&p.who!==now.who&&(p.to===now.who||now.to===p.who)?p:undefined})
 const said=(r:number)=>[before,now].filter((x):x is Event&{who:Member}=>!!x&&x.who!=='you'&&line(x.who)===r).sort((a,b)=>column(a.who)-column(b.who))
 function look(m:Member):Look{
  if(!work)return'hold'
  if(work.state==='stop')return'watch'
  if(halt)return m===work.who?'sad':'hold'
  if(joy)return'play'
  if(now?.who===m)return now.look==='sad'?'sad':goes?'play':'hold'
  // Whoever works is seen to work, also while the person's own words are read.
  if(work.who===m&&(last||work.state==='play'))return goes?'play':'hold'
  return now?.to===m?'hold':spoke.has(m)?goes?'play':'hold':'watch'}
 const other=(m:Member)=>!now||now.who==='you'?undefined:now.who===m?now.to:now.to===m||line(now.who)===line(m)?now.who:undefined
</script>
<div class="hang1">{#each sign as b (b.id)}{@const on=!work||b.id===work.id}<div class={['board1',on&&(work?.state??'rest')]} class:off={!on} aria-hidden={!on}><b>{b.title}</b><span><i></i>{b.says}</span></div>{/each}</div>
<div class="hall"><svg class="land" viewBox="0 0 360 400" preserveAspectRatio="none" aria-hidden="true"><path d="M0 120Q80 84 180 108T360 90V400H0Z" fill="var(--sand)"/><path d="M0 214Q90 186 190 204T360 190V400H0Z" fill="var(--hill)"/></svg>
 {#each [0,1] as r}{@const l=said(r)}<div class="zone">{#each l as x (keyOf(x))}<p class={`talk c${column(x.who)}`} class:half={l.length>1} class:long={long(x)} class:old={x!==now} class:sad={x.look==='sad'} data-said={x.who} aria-label={`${members[x.who].name}：${x.say}`}>{x.say}</p>{/each}</div>
 <div class="six">{#each ids.slice(r*3,r*3+3) as m (m)}{@const p=members[m]}{@const o=other(m)}{@const s=look(m)}<button data-who={m} data-look={s} class:solo={now?.who===m} class:joy class:comp={s==='play'&&!joy&&now?.who!==m} class:turn={!!o&&column(o)<column(m)} aria-pressed={who===m} aria-label={`${p.name}、${p.role}、${p.part}`} onclick={()=>press(m)}><svg class="cone" viewBox="0 0 100 100" preserveAspectRatio="none" aria-hidden="true"><path d="M50 0L92 100H8Z" fill="var(--mascot-yellow)" opacity=".42"/></svg><i>{@html fig(m,s)}</i><span class="plate"><svg class="en" viewBox={`0 0 ${names[m][1].w} 112`} aria-hidden="true"><path d={names[m][1].d}/></svg><svg viewBox={`0 0 ${names[m][0].w} 100`} aria-hidden="true"><path d={names[m][0].d}/></svg><small>{p.part}</small></span></button>{/each}</div>{/each}
 <Producer words={now?.who==='you'&&now.what?{what:now.what,text:now.say}:undefined} stop={halt} moving={goes} reading={whole=>run=!whole} bind:open={self}/></div>

<style common>
 .hang1{position:relative;z-index:4;display:grid;justify-items:center;align-items:start;margin:10px 0 -58px}.hang1+.hall{padding-top:58px}
 .board1{grid-area:1/1;position:relative;box-sizing:border-box;min-width:min(62%,300px);max-width:min(92%,560px);padding:7px 16px 8px;border:2px solid var(--wood);border-radius:5px 7px 4px 8px;background:var(--hair);color:var(--cream);text-align:center;transform-origin:50% -14px;animation:hang .7s ease-out}.board1.off{visibility:hidden;animation:none}@keyframes hang{0%{transform:rotate(-4deg)}35%{transform:rotate(3deg)}70%{transform:rotate(-1.5deg)}}
 .board1:before,.board1:after{content:'';position:absolute;top:-15px;left:30%;width:3px;height:14px;background:var(--wood)}.board1:after{left:auto;right:30%}
 .board1 b{display:block;color:inherit;font-size:var(--size-head);line-height:1.35;word-break:auto-phrase;text-wrap:balance;overflow-wrap:anywhere}.board1 span{display:flex;align-items:center;justify-content:center;gap:8px;margin-top:2px;font-size:var(--size-small);line-height:1.5}
 .board1 i{flex:none;width:10px;height:10px;box-sizing:border-box;border:2px solid var(--cream);border-radius:50%}.board1.play i,.board1.done i{border:0;background:var(--mascot-yellow);box-shadow:0 0 8px 2px var(--mascot-yellow)}.board1.play i{animation:lit 1.3s ease-in-out infinite alternate}.board1.you i{border:0;background:var(--flame)}@keyframes lit{to{opacity:.4}}
 .zone{position:relative;z-index:3;display:flex;align-items:flex-end;justify-content:space-between;gap:10px;box-sizing:border-box;height:74px;padding:8px 8px 10px}
 .talk{position:relative;box-sizing:border-box;max-width:82%;margin:0;padding:6px 12px;border:2px solid var(--main);border-radius:15px;background:var(--white);color:var(--ink);font-weight:700;font-size:var(--size-head);line-height:1.4;text-align:center;word-break:auto-phrase;text-wrap:balance;overflow-wrap:anywhere;animation:say .3s}@keyframes say{from{opacity:0;transform:translateY(8px)}}
 .talk.half{max-width:calc(50% - 5px)}.talk.old{border-color:var(--outline);color:var(--sub);animation:none}.talk.sad{background:var(--sky);border-color:var(--sky-ink)}.talk.c1:not(.half){margin:0 auto}.talk.c2:not(.half){margin-left:auto}
 .talk:after{content:'';position:absolute;bottom:-7px;left:calc(50% - 6px);width:10px;height:10px;transform:rotate(45deg);background:inherit;border:solid;border-color:inherit;border-width:0 2px 2px 0}.talk.c0:after{left:44px}.talk.c2:after{left:auto;right:44px}.talk.half.c1:first-child:after{left:auto;right:20px}.talk.half.c1:last-child:after{left:20px}
 @container hall (max-width:480px){.talk.long{max-width:100%}}
 @container hall (max-width:340px){.zone{height:92px}.talk{padding:5px 8px;font-size:var(--size-body)}}
 @media(prefers-reduced-motion:reduce){.board1,.board1 i,.talk,.six .joy .bd{animation:none}.six i{transition:none}}
</style>
