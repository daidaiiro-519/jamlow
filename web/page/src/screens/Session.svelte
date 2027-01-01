<script lang="ts">
 // The session of the product: the works on tickets, the chosen one on the stage with what the six and the person said of it, and below all work with what only the person can do. A member pressed shows who it is and its own work alone.
 import Bar from '../Bar.svelte'
 import {fig} from '../band'
 import {playing} from '../moves'
 import {thing} from '../word-art'
 import {go,openFrom,openSide} from '../go.svelte'
 import {app} from '../state.svelte'
 import {resume} from '../act.svelte'
 import {count,does,members,sessionName,type Member,type Work} from '../session'
 import {BREAK,eventsOf,firstOf,ticketsOf,type Ticket} from '../stage'
 import Producer from '../Producer.svelte'
 import Myself from '../Myself.svelte'
 import Stage from '../Stage.svelte'
 import Tickets from '../Tickets.svelte'
 let who=$state<Member|''>(''),all=$state(false),self=$state(false),picked=$state('')
 const from=$derived({wishes:app.wishes,sent:app.sent,entries:app.entries,doing:app.doing})
 const tickets=$derived(ticketsOf(app.works,from,app.clock)),chosen=$derived<Ticket|undefined>(tickets.find(t=>t.id===picked)??firstOf(tickets)),events=$derived(chosen?eventsOf(chosen.id,from):BREAK)
 // Another work that moves never takes the stage by itself.
 $effect(()=>{if(chosen&&picked!==chosen.id)picked=chosen.id})
 const of=(m:Member)=>app.works.filter(w=>w.who===m)
 const shown=$derived(who?of(who):app.works),idle=$derived(shown.filter(w=>w.state==='wait'))
 const some=$derived(all||who?idle:idle.slice(0,3))
 // A goal and a wish have no screen of their own under their id: the goal's screen, and the home with the wishes.
 const open=(w:Work)=>{app.kind=w.kind;if(w.to==='goal')openSide('goal');else if(w.to)openFrom(w.to);else go('')}
 playing()
</script>
{#snippet group(name:string,l:Work[],n=l.length,you=false)}{#if n}<h2 class="group1" class:you>{name} {n}件</h2><div class="list">{#each l as w (w.id)}<div class="work1" data-work={w.id} data-who={w.who}><i>{@html fig(w.who,w.state==='play'?'play':w.state==='wait'?'rest':'hold')}</i><span><b>{w.title}</b>{#if w.turn}<strong class="turn">{w.turn}</strong>{w.line}{:else}<em>{members[w.who].name}（{members[w.who].role}）</em>　{w.line}{/if}</span>{#if w.turn}<button class="act go" onclick={()=>open(w)}>{does[w.turn]}</button>{:else if w.asked}<small class="act" role="status">{w.begin?'開始':'再開'}を依頼済み</small>{:else if w.asked===false&&w.state==='stop'}<button class="act" data-hold={!!app.sending||undefined} disabled={!app.ready} onclick={e=>resume(w.task,e,w.id)}>{w.begin?'開始':'再開'}を依頼</button>{/if}</div>{/each}</div>{/if}{/snippet}
<Bar to="ホーム" back={()=>go('')}/>
<h1 class="session">{sessionName()}の<wbr>セッション</h1>
<p class="sum"><span>作業中 <b>{count(app.works,'play')}</b></span><span class:you={count(app.works,'you')>0}>あなたの操作待ち <b>{count(app.works,'you')}</b></span>{#if count(app.works,'stop')}<span class="you">更新なし <b>{count(app.works,'stop')}</b></span>{/if}<span>開始前 <b>{count(app.works,'wait')}</b></span></p>
{#if tickets.length}<Tickets list={tickets} chosen={chosen?.id??''} told={id=>eventsOf(id,from)} pick={id=>picked=id}/>{/if}
{#key chosen?.id}<Stage work={chosen} {events} {who} press={m=>who=who===m?'':m} bind:self/>{/key}
{#if self}<Myself close={()=>self=false}/>{/if}
{#if who}{@const p=members[who]}<div class="person">{@html thing(who)}<div><b>{p.name}</b><p>{p.is}<br>{p.role}：{p.means}<br>担当：{p.part}（{p.plays}）<br>行き詰まったとき：{p.stuck}</p></div></div>{/if}
{#if shown.length}{@render group('あなたの操作待ち',shown.filter(w=>w.state==='you'),undefined,true)}{@render group('更新なし',shown.filter(w=>w.state==='stop'),undefined,true)}{@render group('作業中',shown.filter(w=>w.state==='play'))}{@render group('開始前',some,idle.length)}{#if some.length<idle.length}<button class="quiet more1" onclick={()=>all=true}>開始前をすべて表示（{idle.length}件）</button>{/if}
{:else}<p class="none1">{who?'担当する作業はありません':'作業はありません'}</p>{/if}
{#if app.problem}<p class="problem" role="alert">{app.problem}</p>{/if}
{#if who}<button class="quiet more1" onclick={()=>who=''}>全員の作業を表示</button>{/if}

<style common>
 .session{margin:16px 2px 12px;word-break:keep-all;overflow-wrap:anywhere;font-size:var(--size-top);line-height:1.3;color:var(--main)}
 .sum{display:flex;flex-wrap:wrap;justify-content:center;gap:4px 14px;margin:0 0 10px;font-size:var(--size-text);line-height:1.5}.sum b{color:var(--main);font-size:var(--size-title)}.sum .you b{color:var(--notice-ink)}
 .person{display:grid;grid-template-columns:92px 1fr;gap:12px;align-items:center;margin:12px 0 0;padding:10px 14px;border-radius:16px;background:var(--mint)}.person :global(svg){display:block;width:100%}.person b{display:block;font-size:var(--size-title);line-height:1.35;color:var(--main)}.person p{margin:0;word-break:auto-phrase;font-size:var(--size-text);line-height:1.55}
 .group1{margin:18px 2px 6px;font-size:var(--size-head);line-height:1.4;color:var(--main)}.group1.you{color:var(--notice-ink)}
 .work1{display:flex;align-items:center;gap:10px;padding:9px 12px}.work1+.work1{border-top:1px solid var(--line)}.work1 i{flex:none;width:52px}.work1 span{flex:1;min-width:0;font-size:var(--size-small);line-height:1.5;color:var(--sub);overflow-wrap:anywhere}.work1 b{display:block;font-size:var(--size-body);line-height:1.4;color:var(--ink)}.work1 em{font-style:normal;font-weight:700;color:var(--main)}
 .work1 .turn{display:inline-block;margin-right:7px;padding:0 8px;border-radius:9px;background:var(--notice);color:var(--white);font-weight:700}
 .work1 .act{flex:none;width:auto;min-height:44px;margin:0;padding:0 14px!important;font-size:var(--size-text);white-space:nowrap}.work1 small.act{display:flex;align-items:center;color:var(--main);font-weight:700}
 @media(max-width:560px){.work1:has(.act){flex-wrap:wrap}.work1:has(.act)>span{flex:1 0 calc(100% - 62px)}.work1 .act{margin-left:62px}.work1 small.act{padding:0!important;min-height:0}}
 .more1{display:block;width:100%;margin-top:10px}.none1{margin:14px 0 0;padding:14px;border-radius:16px;background:var(--paper);text-align:center;font-size:var(--size-text)}
</style>
