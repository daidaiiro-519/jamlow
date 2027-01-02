<script lang="ts">
 import {named} from './doing'
 import GoalView from './Goal.svelte'
 import ScenesView from './Scenes.svelte'
 import StructureView from './Structure.svelte'
 import {goalName} from './goal'
 import DeviceView from './DeviceCheck.svelte'
 import {passes,PROBE} from './device'
 import Talk from './Talk.svelte'
 import {inPage} from './reply'
 import Dino from './Dino.svelte'
 import PrinciplesView from './Principles.svelte'
 import MixView from './Mix.svelte'
 import Bar from './Bar.svelte'
 import Top from './Top.svelte'
 import Home from './screens/Home.svelte'
 import Past from './screens/Past.svelte'
 import Session from './screens/Session.svelte'
 import Review from './screens/Review.svelte'
 import Unplanned from './screens/Unplanned.svelte'
 import Item from './screens/Item.svelte'
 import News from './screens/News.svelte'
 import Changes from './screens/Changes.svelte'
 import Lacking from './screens/Lacking.svelte'
 import Adopt from './screens/Adopt.svelte'
 import Alter from './screens/Alter.svelte'
 import Check from './screens/Check.svelte'
 import Unkept from './Unkept.svelte'
 import Next from './Next.svelte'
 import AdoptGoal from './screens/AdoptGoal.svelte'
 import {nextOf} from './next'
 import {closeSide,goBack,openMember,go,quiet,toMoved,talkTo} from './go.svelte'
 import {guard,mend,press,pressGoal,pressMix,adoptAll,respond,showSaving} from './act.svelte'
 import {stopWalk,followCheck} from './check.svelte'
 import {listen} from './sync.svelte'
 import {app,backSide,backTo,REVIEW,isWide} from './state.svelte'
 listen();showSaving();followCheck()
 // Turning the screen changes only the look: every part stays the same one, so what is open or typed stays too.
 const next=$derived(nextOf())
 const turn=()=>{app.wide=isWide()}
 $effect(()=>{const o=new ResizeObserver(turn);o.observe(document.documentElement);addEventListener('resize',turn);document.addEventListener('visibilitychange',turn);return()=>{o.disconnect();removeEventListener('resize',turn);document.removeEventListener('visibilitychange',turn)}})
 $effect(()=>{const c=document.documentElement.classList;c.toggle('wide',app.wide);c.toggle('chat',app.wide&&app.talking)})
</script>
<svelte:window onclickcapture={press} onkeydown={e=>{if(e.key==='Escape'){if(app.talking)app.talking=false;else if(app.walk&&!app.asking)stopWalk();else if(app.halfway)return;else if(app.asking)app.asking='';else if(app.altering)app.altering=false;else if(app.lacking)app.lacking=false;else if(app.news)quiet()}}}/>
<article class:home={!app.open} class:walking={!!app.walk} class:own={!!app.stop?.own&&app.walk?.id===app.open}><div class="body">
{#if app.formal}<p class="trial"><b>検証環境</b><button class="dev" class:no={app.device&&!passes(app.device)} onclick={()=>go('device')}>{app.device?.name??'iPhone'}の検査<i>{app.device?passes(app.device)?'合格':'不合格':'未検査'}</i></button><a href={app.formal} target="_blank" rel="noopener">正式版を開く</a></p>{/if}
{#if !app.open}
<Home/>
{:else if app.open==='goal'&&app.goal}
 <Bar to={backTo(app.fromList)} back={goBack}/><div class="goals">{#key app.kind}<GoalView work={app.drafting} now={app.clock} of={app.kind} goal={app.goal} met={app.v.met} reach={app.v.sort==='fresh'?app.v.ahead:app.v.reach} ready={app.ready} problem={app.asking&&app.goal.next?'':app.problem} {go} look={id=>({id,...app.v.looks[id]})} sending={!!app.sending} consult={()=>talkTo(app.kind)} rank={id=>{const n=app.order.ids.indexOf(id);return n<0?1e6:n}} judge={app.v.ripe} press={pressGoal} stateOf={id=>{const i=app.v.list.find(x=>x.id===id);return named(i?.is)||'案の作成'}}/>{/key}</div>
{:else if app.open==='structure'&&(app.structure||app.product)}
 <Bar to={backSide()} back={closeSide}/><Top title={`${app.kind==='product'?'プロダクト':'ハーネス'}の構成`} sub={app.kind==='product'?'できることと仕組み':'AIの役割と仕組み'} s={1}/>{#if app.product}<ScenesView scenes={app.v.scenes} url={app.scenes?.url}/>{/if}{#if app.structure}{#if app.product}<h2 class="chart">構成図</h2>{/if}<div class="whole">{#key app.kind}<StructureView s={app.structure} guard={app.kind==='product'?{...app.security,ready:app.ready,busy:!!app.sending,problem:app.problem,start:guard,mend}:undefined} go={id=>id==='harness'?(app.kind='harness',scrollTo(0,0)):go(id)}/>{/key}</div>{/if}
{:else if app.open==='device'||app.open===PROBE}
 <Bar to={app.open===PROBE?'検査の結果':backTo()} back={()=>go(app.open===PROBE?'device':'')}/>{#key app.open}<DeviceView d={app.device} probe={app.open===PROBE} found={app.found} {go}/>{/key}
{:else if app.open==='changes'}
<Changes/>
{:else if app.open==='session'}
<Session/>
{:else if app.open==='history'}
<Past/>
{:else if app.open==='review'||app.open in REVIEW}
<Review/>
{:else if app.open.startsWith('M-')}
 <Bar to={backTo()} back={()=>go('')}/>
 {#if app.mixed}{#key app.mixed.on}<MixView m={app.mixed} words={app.words} conds={id=>app.v.acceptOf(id).length} ready={app.ready} sending={!!app.sending} problem={app.problem} go={openMember} act={pressMix} adopt={adoptAll}/>{/key}{:else}<div class="mixview"><h1>この組み合わせは終了しました</h1><p>アイテムの採用か変更により、まとめて検討する対象ではなくなりました。</p></div>{/if}
{:else if app.it&&!app.w}
<Unplanned it={app.it}/>
{:else if app.it&&app.w}
<Item it={app.it} w={app.w}/>
{:else}
<!-- What was open has gone or can't be read: never an empty screen. -->
<Home/>
{/if}
{#if app.news}<News/>{/if}
</div>{#if app.moved.length&&!app.open&&!app.news&&!app.draft&&!app.taken}<button class="moved" onclick={toMoved}>更新 {app.moved.length}件</button>{/if}{#if next}<Next n={next}/>{:else if app.asks}<div class="say"><button class="ask" onclick={()=>talkTo()}><Dino s={0} head/><span>{app.heard?'返信が届きました':app.awaited?'返信を待っています':`${app.toWhom}への要望`}</span>{#if app.heard}<i>{app.it?app.v.answered.filter(s=>app.v.targetOf(s)===app.it!.id).length:app.v.heardHere.length}</i>{/if}<b><svg viewBox="0 0 24 24" aria-hidden="true"><path d="M12 19V6M6 11l6-6 6 6" fill="none" stroke="currentColor" stroke-width="2.600" stroke-linecap="round" stroke-linejoin="round"/></svg></b></button></div>{/if}</article>
{#if app.reading}<PrinciplesView close={()=>app.reading=false}/>{/if}
{#if app.talking}<Talk said={app.said} entries={app.entries} live={app.live} settled={app.settled} bind:at={app.talkAt} talks={app.v.talks} targetOf={app.v.targetOf} respond={s=>respond(s)} {inPage} about={app.open==='goal'&&app.talkAt===app.kind?goalName(app.kind):undefined} close={()=>app.talking=false} {go}/>{/if}
{#if app.lacking}<Lacking/>{/if}
{#if app.altering&&app.it&&app.w}<Alter it={app.it} w={app.w}/>{/if}
{#if app.asking==='goal'&&app.open==='goal'&&app.goal?.next}<AdoptGoal/>{/if}
{#if app.asking&&app.it&&app.w}<Adopt it={app.it} w={app.w}/>{/if}
<Check/>
<Unkept/>

<style common>
 .chart{margin:20px 0 0;font-size:var(--size-head);color:var(--main)}
 :global(.rec){display:table;margin:0 auto 2px;font:700 var(--size-note)/1.6 sans-serif;color:var(--white);background:var(--notice-ink);border-radius:8px;padding:0 9px}:global(.rec.in){display:inline-block;margin:0 8px 0 0}
 article{padding:10px var(--side) 40px}
 .trial{display:flex;justify-content:space-between;align-items:center;margin:0 0 10px;padding:0 6px 0 14px;border-radius:14px;background:var(--cream);color:var(--notice-ink);font-size:var(--size-text)}.trial b{color:inherit}
 .dev{border:0!important;background:none!important;padding:0!important;min-height:44px;font-size:var(--size-text)!important;font-weight:400!important;color:var(--ink)!important}
 .dev i{margin-left:6px;font:700 var(--size-note)/1.6 sans-serif;border-radius:9px;padding:1px 8px;background:var(--mint);color:var(--main)}.dev.no i{background:var(--cloth);color:var(--white)}
 .trial a{display:flex;align-items:center;min-height:44px;padding:0 10px;color:var(--main);font-weight:700}.whole{border:1px solid var(--line);border-radius:18px;background:var(--white);padding:10px 14px 6px;margin-top:12px}
 .moved{position:fixed;z-index:5;left:50%;bottom:calc(84px + env(safe-area-inset-bottom));transform:translateX(-50%);font:inherit;font-size:var(--size-body);font-weight:700;min-height:44px;padding:8px 20px;border:0;border-radius:22px;background:var(--main);color:var(--white);box-shadow:0 6px 18px var(--shade);cursor:pointer;animation:show .2s}
 :global(.newly){box-shadow:inset 0 0 0 3px var(--notice)!important}
 .say{position:fixed;z-index:4;left:0;right:0;bottom:0;background:var(--white);border-top:1px solid var(--line);padding:7px 14px calc(8px + env(safe-area-inset-bottom))}
 article:has(>.say){padding-bottom:calc(92px + env(safe-area-inset-bottom))}article:has(>:global(.nextbar)){padding-bottom:calc(136px + env(safe-area-inset-bottom))}article:has(>.moved){padding-bottom:calc(150px + env(safe-area-inset-bottom))}article:has(>:global(.nextbar))>.moved{bottom:calc(126px + env(safe-area-inset-bottom))}article:has(>:global(.nextbar)):has(>.moved){padding-bottom:calc(192px + env(safe-area-inset-bottom))}:global(html:has(.say)){scroll-padding-bottom:80px}:global(html:has(.nextbar)){scroll-padding-bottom:124px}
 .ask{font:inherit;background:var(--white);border:1px solid var(--outline);cursor:pointer;display:flex;align-items:center;gap:10px;width:100%;max-width:592px;margin:0 auto;border-radius:28px!important;padding:5px 6px 5px 12px!important;min-height:54px;text-align:left;font-weight:400!important;font-size:var(--size-body)!important;color:var(--sub)!important}
 .ask span{flex:1}.ask b{width:42px;height:42px;flex:none;border-radius:50%;background:var(--active);color:var(--main);display:grid;place-items:center}.ask b svg{width:24px}
 .ask i{min-width:21px;border-radius:11px;background:var(--cloth);color:var(--white);font:700 var(--size-small)/21px sans-serif;text-align:center}
 :global(u){text-decoration:none;display:inline-grid;place-items:center;flex:none;width:23px;height:23px;border-radius:50%;background:var(--main);color:var(--white);font:700 var(--size-small)/1 sans-serif;box-shadow:0 0 0 2px var(--white);margin-left:8px;vertical-align:middle}
 :global(u.hit){animation:hit .5s 3}:global(ol u){margin-left:0!important}:global(html:has(.walking)){scroll-padding-bottom:290px}article.walking{padding-bottom:330px}
 .own .body>:global(div:not(.bar)>:not(h1):not(.fixed)){display:none}
</style>
