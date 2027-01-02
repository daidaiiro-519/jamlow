<script lang="ts">
 // The session of the product: first the stage, where the works that go on take turns with what the six and the person said of them, then each work once on a ticket with what only the person can do. A ticket pressed keeps its work on the stage; a member pressed shows who it is and its own work alone.
 import {tick} from 'svelte'
 import Tabs from '../Tabs.svelte'
 import {playing} from '../moves'
 import {thing} from '../word-art'
 import {go,openFrom,openSide} from '../go.svelte'
 import {app} from '../state.svelte'
 import {resume} from '../act.svelte'
 import {count,does,members,sessionName,type Member,type Work} from '../session'
 import {BREAK,eventsOf,firstOf,markOf,roundOf,stateOf,ticketsOf,type Ticket} from '../stage'
 import Myself from '../Myself.svelte'
 import Stage from '../Stage.svelte'
 import Made from '../Ticket.svelte'
 let who=$state<Member|''>(''),all=$state(false),self=$state(false),held=$state(''),at=$state('')
 const from=$derived({wishes:app.wishes,sent:app.sent,entries:app.entries,doing:app.doing,past:app.v.pastOf})
 const tickets=$derived(ticketsOf(app.works,from,app.clock)),round=$derived(roundOf(tickets))
 // What the person pressed stays; the others take turns, from the one that moved last.
 const chosen=$derived<Ticket|undefined>(tickets.find(t=>t.id===held)??round.find(t=>t.id===at)??firstOf(round)),events=$derived(chosen?eventsOf(chosen.id,from):BREAK),turns=$derived(chosen?.id!==held&&round.length>1)
 $effect(()=>{if(chosen&&chosen.id!==held&&at!==chosen.id)at=chosen.id})
 // The order of the turns stays while works move on, so that none is passed over.
 const order=$derived(round.map(t=>t.id).sort()),next=()=>{at=order[(order.indexOf(chosen?.id??'')+1)%order.length]}
 // Every sign that takes its turn is there, so that the longest name sets the height and nothing below moves.
 const sign=$derived(chosen?(turns?round:[chosen]).map(t=>({id:t.id,title:t.title,says:stateOf(t,eventsOf(t.id,from),app.clock)})):[{id:'',title:'休憩中',says:'進行中の作業はありません'}])
 const alert=$derived(([['操作待ち',count(app.works,'you')],['更新なし',count(app.works,'stop')]] as [string,number][]).find(x=>x[1])),soft=()=>matchMedia('(prefers-reduced-motion:reduce)').matches?'auto' as const:'smooth' as const
 const jump=()=>{who='';void tick().then(()=>document.querySelector('.group1')?.scrollIntoView({behavior:soft(),block:'start'}))}
 const show=(id:string)=>{held=id;scrollTo({top:0,behavior:soft()})}
 const of=(m:Member)=>app.works.filter(w=>w.who===m)
 const shown=$derived(who?of(who):app.works),on=(w:Ticket)=>tickets.some(t=>t.id===w.id)
 // What takes its turn on the stage always has its ticket in sight.
 const idle=$derived(shown.filter(w=>w.state==='wait').sort((a,b)=>+on(b)-+on(a))),some=$derived(all||who?idle:idle.slice(0,Math.max(3,idle.filter(on).length)))
 const done=$derived(who?[]:tickets.filter(t=>t.state==='done'))
 const lineOf=(w:Ticket)=>{const t=tickets.find(t=>t.id===w.id);return t?.state==='done'?'完了':w.turn?w.line:`${members[w.who].name}・${t&&markOf(t,eventsOf(t.id,from))==='差し戻し'?'差し戻し・':''}${w.line}`}
 // A goal and a wish have no screen of their own under their id: the goal's screen, and the home with the wishes.
 const open=(w:Ticket)=>{app.kind=w.kind;if(w.to==='goal')openFrom('goal');else if(w.to)openFrom(w.to);else go('')}
 playing()
</script>
{#snippet group(name:string,l:Ticket[],n=l.length,you=false)}{#if n}<h2 class="group1" class:you>{name} {n}件</h2><div class="tickets">{#each l as w (w.id)}<Made id={w.id} title={w.title} work={w.state==='done'?undefined:w as Work} line={lineOf(w)} late={w.state==='stop'} on={chosen?.id===w.id} onclick={on(w)?()=>show(w.id):undefined}>{#if w.turn}<button class="act" onclick={()=>open(w)}>{does[w.turn]}</button>{:else if w.asked}<small class="act" role="status">{w.begin?'開始':'再開'}を依頼済み</small>{:else if w.asked===false&&w.state==='stop'}<button class="act" data-hold={!!app.sending||undefined} disabled={!app.ready} onclick={e=>resume(w.task,e,w.id)}>{w.begin?'開始':'再開'}を依頼</button>{/if}</Made>{/each}</div>{/if}{/snippet}
<Tabs at="session"/>
<div class="head1"><h1 class="session">{sessionName()}の<wbr>セッション</h1>{#if alert}<button class="waits" onclick={jump}>{alert[0]} {alert[1]}件</button>{/if}</div>
<div class="live1"><Stage work={chosen} {events} {sign} next={turns?next:undefined} {who} press={m=>who=who===m?'':m} bind:self/></div>
{#if self}<Myself close={()=>self=false}/>{/if}
{#if who}{@const p=members[who]}<div class="person">{@html thing(who)}<div><b>{p.name}</b><p>{p.is}<br>{p.role}：{p.means}<br>担当：{p.part}（{p.plays}）<br>行き詰まったとき：{p.stuck}</p></div></div>{/if}
{#if shown.length||done.length}{@render group('あなたの操作待ち',shown.filter(w=>w.state==='you'),undefined,true)}{@render group('更新なし',shown.filter(w=>w.state==='stop'),undefined,true)}{@render group('作業中',shown.filter(w=>w.state==='play'))}{@render group('待機中',shown.filter(w=>w.state==='hold'))}{@render group('開始前',some,idle.length)}{#if some.length<idle.length}<button class="quiet more1" onclick={()=>all=true}>開始前をすべて表示（{idle.length}件）</button>{/if}{@render group('完了',done)}
{:else}<p class="none1">{who?'担当する作業はありません':'作業はありません'}</p>{/if}
{#if app.problem}<p class="problem" role="alert">{app.problem}</p>{/if}
{#if who}<button class="quiet more1" onclick={()=>who=''}>全員の作業を表示</button>{/if}

<style common>
 .head1{display:flex;align-items:center;justify-content:space-between;gap:10px;min-height:44px;margin:12px 2px 4px}.session{min-width:0;margin:0;word-break:keep-all;overflow-wrap:anywhere;font-size:var(--size-title);line-height:1.3;color:var(--main)}
 .waits{flex:none;min-height:44px;margin:0;padding:0 14px!important;border:1.5px solid var(--notice-ink)!important;border-radius:22px!important;background:var(--white);color:var(--notice-ink);font-weight:700;font-size:var(--size-text)}
 .person{display:grid;grid-template-columns:92px 1fr;gap:12px;align-items:center;margin:12px 0 0;padding:10px 14px;border-radius:16px;background:var(--mint)}.person :global(svg){display:block;width:100%}.person b{display:block;font-size:var(--size-title);line-height:1.35;color:var(--main)}.person p{margin:0;word-break:auto-phrase;font-size:var(--size-text);line-height:1.55}
 .group1{scroll-margin-top:60px;margin:18px 2px 6px;font-size:var(--size-head);line-height:1.4;color:var(--main)}.group1.you{color:var(--notice-ink)}
 .tickets{display:grid;gap:10px}
 .more1{display:block;width:100%;margin-top:10px}.none1{margin:14px 0 0;padding:14px;border-radius:16px;background:var(--paper);text-align:center;font-size:var(--size-text)}
</style>
