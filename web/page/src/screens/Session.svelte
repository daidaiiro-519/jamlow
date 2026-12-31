<script lang="ts">
 // The session of the product: the six on a stage, each moving only while work it takes goes on, and the work itself below. One pressed shows who it is and its own work alone.
 import Bar from '../Bar.svelte'
 import {fig} from '../band'
 import {playing} from '../moves'
 import {thing} from '../word-art'
 import {go} from '../go.svelte'
 import {app} from '../state.svelte'
 import {count,ids,lookOf,members,sessionName,signOf,signs,type Member,type Work} from '../session'
 let who=$state<Member|''>(''),all=$state(false)
 const of=(m:Member)=>app.works.filter(w=>w.who===m)
 const shown=$derived(who?of(who):app.works),idle=$derived(shown.filter(w=>w.state==='stop'||w.state==='wait').sort((a,b)=>Number(b.state==='stop')-Number(a.state==='stop')))
 const some=$derived(all||who?idle:idle.slice(0,3))
 playing()
</script>
{#snippet group(name:string,n:number,l:Work[],you=false)}{#if n}<h2 class="group1" class:you>{name} {n}件</h2><div class="list">{#each l as w (w.id)}<div class="work1" data-work={w.id} data-who={w.who}><i>{@html fig(w.who,w.state==='play'?'play':'hold')}</i><span><b>{w.title}</b><em>{members[w.who].name}（{members[w.who].role}）</em>　{w.line}</span></div>{/each}</div>{/if}{/snippet}
<Bar to="ホーム" back={()=>go('')}/>
<h1 class="session">{sessionName()}の<wbr>セッション</h1>
<div class="hall"><svg class="land" viewBox="0 0 360 400" preserveAspectRatio="none" aria-hidden="true"><path d="M0 120Q80 84 180 108T360 90V400H0Z" fill="var(--sand)"/><path d="M0 214Q90 186 190 204T360 190V400H0Z" fill="var(--hill)"/></svg>
 <p class="sum"><span>作業中 <b>{count(app.works,'play')}</b></span><span class:you={count(app.works,'you')>0}>あなたの操作待ち <b>{count(app.works,'you')}</b></span><span>待機中 <b>{count(app.works,'wait','stop')}</b></span></p>
 <div class="six">{#each ids as m,n (m)}{@const p=members[m]}{@const look=lookOf(of(m))}{@const sign=signOf(of(m))}<button data-who={m} data-look={look} aria-pressed={who===m} aria-label={`${p.name}、${p.role}、${p.part}、${[look==='play'?'作業中':'',sign?signs[sign]:''].filter(Boolean).join('、')||'作業なし'}`} onclick={()=>who=who===m?'':m}>{#if look==='play'}<svg class="cone" viewBox="0 0 100 100" preserveAspectRatio="none" aria-hidden="true"><path d="M50 0L92 100H8Z" fill="var(--mascot-yellow)" opacity=".42"/></svg>{/if}{#if sign}<em class={`sign ${sign}`}>{signs[sign]}</em>{:else if look==='play'}<em class="says" style={`animation-delay:${(n*1.2-7.2).toFixed(1)}s`}>{p.says}</em>{/if}<i>{@html fig(m,look)}</i><span class="plate"><span><b>{p.name}</b><strong>{p.role}</strong>{p.part}</span></span></button>{/each}</div></div>
{#if who}{@const p=members[who]}<div class="person">{@html thing(who)}<div><b>{p.name}</b><p>{p.is}<br>{p.role}：{p.means}<br>担当：{p.part}（{p.plays}）</p></div></div>{/if}
{#if shown.length}{@render group('あなたの操作待ち',count(shown,'you'),shown.filter(w=>w.state==='you'),true)}{@render group('作業中',count(shown,'play'),shown.filter(w=>w.state==='play'))}{@render group('待機中',idle.length,some)}{#if some.length<idle.length}<button class="quiet more1" onclick={()=>all=true}>待機中をすべて表示（{idle.length}件）</button>{/if}
{:else}<p class="none1">{who?'担当する作業はありません':'作業はありません'}</p>{/if}
{#if who}<button class="quiet more1" onclick={()=>who=''}>全員の作業を表示</button>{/if}

<style common>
 .session{margin:16px 2px 12px;word-break:keep-all;overflow-wrap:anywhere;font-size:var(--size-top);line-height:1.3;color:var(--main)}
 .hall{container:hall/inline-size;position:relative;overflow:hidden;border-radius:18px;background:var(--cream)}.hall .land{position:absolute;inset:0;width:100%;height:100%}
 .sum{position:relative;display:flex;flex-wrap:wrap;justify-content:center;gap:4px 14px;margin:0;padding:12px 10px 0;font-size:var(--size-text);line-height:1.5}.sum b{color:var(--main);font-size:var(--size-title)}.sum .you b{color:var(--notice-ink)}
 .six{position:relative;display:grid;grid-template-columns:repeat(3,1fr);padding:0 6px 12px}
 .six button{position:relative;display:block;min-width:0;padding:30px 0 0!important;border:0!important;border-radius:14px!important;background:none!important;box-shadow:none!important;color:var(--ink);font-weight:400;line-height:1.35}
 .six button:before{content:'';position:absolute;left:0;right:0;bottom:64px;height:16px;background:var(--desk);border-bottom:5px solid var(--wood)}
 .cone{position:absolute;left:50%;top:0;width:118%;height:calc(100% - 64px);transform:translateX(-50%)}.six i{position:relative;z-index:1;display:block;width:min(100%,150px);margin:0 auto}
 .plate{position:relative;z-index:1;display:block;height:64px;padding:7px 2px 0;font-size:var(--size-note);text-align:center}.plate b{display:block;font-size:var(--size-head);color:var(--main);line-height:1.2}.plate strong{display:block}
 .plate span{display:inline-block;padding:1px 6px 3px;border-radius:12px;background:var(--glass);white-space:nowrap}.six [aria-pressed=true] .plate span{background:var(--main);color:var(--white)}.six [aria-pressed=true] .plate b{color:var(--white)}
 .sign,.says{position:absolute;z-index:2;top:5px;left:50%;transform:translateX(-50%);padding:1px 9px;border-radius:11px;border:2px solid var(--outline);background:var(--white);font:700 var(--size-note)/1.5 sans-serif;white-space:nowrap}
 .sign.you{background:var(--notice);border-color:var(--notice);color:var(--white)}.sign.stop{border-color:var(--notice);color:var(--notice-ink)}
 .says{padding:1px 8px;border-color:var(--main);background:var(--main);color:var(--white);animation:says 7.2s infinite}@keyframes says{0%,42%{opacity:1}48%,94%{opacity:0}100%{opacity:1}}
 @container hall (max-width:300px){.says{padding:1px 5px}}@media(prefers-reduced-motion:reduce){.says{animation:none}}@container hall (min-width:700px){.six{grid-template-columns:repeat(6,1fr);padding-top:14px}}
 .person{display:grid;grid-template-columns:92px 1fr;gap:12px;align-items:center;margin:12px 0 0;padding:10px 14px;border-radius:16px;background:var(--mint)}.person :global(svg){display:block;width:100%}.person b{display:block;font-size:var(--size-title);line-height:1.35;color:var(--main)}.person p{margin:0;word-break:auto-phrase;font-size:var(--size-text);line-height:1.55}
 .group1{margin:18px 2px 6px;font-size:var(--size-head);line-height:1.4;color:var(--main)}.group1.you{color:var(--notice-ink)}
 .work1{display:flex;align-items:center;gap:10px;padding:9px 12px}.work1+.work1{border-top:1px solid var(--line)}.work1 i{flex:none;width:52px}.work1 span{flex:1;min-width:0;font-size:var(--size-small);line-height:1.5;color:var(--sub);overflow-wrap:anywhere}.work1 b{display:block;font-size:var(--size-body);line-height:1.4;color:var(--ink)}.work1 em{font-style:normal;font-weight:700;color:var(--main)}
 .more1{display:block;width:100%;margin-top:10px}.none1{margin:14px 0 0;padding:14px;border-radius:16px;background:var(--paper);text-align:center;font-size:var(--size-text)}
</style>
