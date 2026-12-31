<script lang="ts">
 // Items that belong together: what they share, and one press that puts them together. Related items stay as they are and are adopted in one press; duplicates become one.
 import Art from './Art.svelte'
 import Dino from './Dino.svelte'
 import Unkept from './Unkept.svelte'
 import {app} from './state.svelte'
 import type {Mixed} from './query'
 import type {Words} from './words'
 let {m,words,conds,ready,sending,problem,go,act,adopt}:{m:Mixed;words:{[id:string]:Words};conds:(id:string)=>number;ready:boolean;sending:boolean;problem:string;go:(id:string)=>void;act:(what:'mix'|'apart'|'undo',e:Event)=>void;adopt:(picks:{[id:string]:string},e:Event)=>void}=$props()
 let own=$state<{[id:string]:string}>({}), sure=$state(false), sheet=$state<HTMLElement>()
 let n=$derived(m.items.length), same=$derived(m.kind==='same'), picks=$derived(Object.fromEntries(m.ids.map(i=>[i,own[i]??words[i]?.pick?.name??words[i]?.answers[0].name])))
 $effect(()=>{if(sure)sheet?.focus({preventScroll:true})})
</script>
<svelte:window onkeydown={e=>{if(sure&&!app.halfway&&e.key==='Escape'){e.stopPropagation();sure=false}}}/>
<div class="mixview">
<h1>{m.on?m.name:`まとめて検討できる${n}件`}</h1>
<div class="scene" class:on={m.on} style:--n={Math.ceil(n/2)}>
 <svg viewBox="0 0 360 236" preserveAspectRatio="none" aria-hidden="true"><circle cx="328" cy="138" r="13" fill="var(--sun)"/><path d="M0 148Q100 124 210 146T360 138V236H0Z" fill="var(--sand)"/><path d="M0 200Q100 176 210 196T360 188V236H0Z" fill="var(--hill)"/></svg>
 <div class="cards" aria-hidden={m.on}>{#each m.items as i (i.id)}<div class="card"><Art kind={i.art}/>{i.title}</div>{/each}</div>
 {#if m.on}<div class="joint"><span>{#each m.items as i (i.id)}<Art kind={i.art}/>{/each}</span><b>{same?'1件に統合':`${n}件をまとめて検討`}</b></div>{/if}
 <div class="dance"><Dino s={m.on?4:0}/></div>
</div>
<dl><dt>共通点</dt><dd>{m.shared}</dd><dt>理由</dt><dd>{m.why}</dd>{#if !m.on||same}<dt>結果</dt><dd>{same?`1件に統合し、受け入れ条件${m.on?`${conds(m.into!)}件`:''}と要望を引き継ぎ`:`アイテムは${n}件のまま、1回で採用`}</dd>{/if}</dl>
{#if !m.on}<button class="go big" data-hold={sending||undefined} disabled={!ready} onclick={e=>act('mix',e)}>Mixでまとめる</button><button class="quiet mid" data-hold={sending||undefined} disabled={!ready} onclick={e=>act('apart',e)}>別々に検討する</button>
{:else if same}<button class="go big" onclick={()=>go(m.into!)}>統合したアイテムを開く</button><button class="quiet mid" data-hold={sending||undefined} disabled={!ready} onclick={e=>act('undo',e)}>元に戻す</button>
{:else}<div class="plans2">{#each m.items as i (i.id)}<section><button class="open" onclick={()=>go(i.id)}><Art kind={i.art}/><b>{i.title}</b><svg viewBox="0 0 24 24" aria-hidden="true"><path d="M9 5l7 7-7 7" fill="none" stroke="currentColor" stroke-width="2.600" stroke-linecap="round" stroke-linejoin="round"/></svg></button>
  <div role="group" aria-label={`${i.title}の案`}>{#each words[i.id].answers as a (a.name)}<button class="plan" aria-pressed={picks[i.id]===a.name} onclick={()=>own={...own,[i.id]:a.name}}><span>{#if a.name===words[i.id].pick?.name}<i class="rec in">推奨</i>{/if}{a.name}</span></button>{/each}</div></section>{/each}</div>
 <button class="go big" data-hold={sending||undefined} disabled={!ready} aria-haspopup="dialog" onclick={()=>sure=true}>{n}件をまとめて採用する</button><button class="quiet mid" data-hold={sending||undefined} disabled={!ready} onclick={e=>act('undo',e)}>元に戻す</button>{/if}
{#if problem&&!sure}<p class="problem" role="alert">{problem}</p>{/if}
</div>
{#if sure}
 <!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_static_element_interactions -->
 <div class="shade" onclick={()=>{if(!sending&&!app.halfway)sure=false}}></div>
 <div class="ask2" role="dialog" aria-modal="true" aria-label="まとめて採用" tabindex="-1" bind:this={sheet}><h2>{n}件をまとめて採用</h2><ul>{#each m.items as i (i.id)}<li><Art kind={i.art}/><span><small>{i.title}</small><b>{picks[i.id]}</b></span></li>{/each}</ul>
  <p>採用すると「実装待ち」になります。受け入れは、アイテムごとに行います。</p>{#if problem}<p class="problem" role="alert">{problem}</p>{/if}
  {#if app.stuck}<Unkept inside={()=>sure=false}/>{/if}{#if !app.stuck||app.stuck.stage==='back'}<div class="two"><button class="re" data-hold={sending||undefined} onclick={()=>sure=false}>キャンセル</button><button class="go" data-hold={sending||undefined} onclick={e=>adopt(picks,e)}>採用する</button></div>{/if}</div>{/if}
<style common>
 h1{font-size:var(--size-top);line-height:1.5;margin:12px 0 10px}
 .scene{position:relative;border-radius:18px;overflow:hidden;background:var(--cream);height:calc(130px + 106px*var(--n))}.scene>svg{position:absolute;inset:0;width:100%;height:100%}
 .cards{position:absolute;inset:16px 14px auto;display:grid;grid-template-columns:1fr 1fr;gap:12px 20px}.card{height:94px;box-sizing:border-box;background:var(--white);border:3px solid var(--mascot);border-radius:16px;display:flex;flex-direction:column;align-items:center;justify-content:center;gap:5px;padding:4px 7px;font-size:var(--size-small);font-weight:700;line-height:1.35;text-align:center;text-wrap:balance;color:var(--ink)}
 .card :global(svg),.joint :global(svg),li :global(svg){width:38px;height:32px;border-radius:9px;flex:none}
 .on .card{animation:left .5s cubic-bezier(.5,-.3,.4,1.2) both}.on .card:nth-child(even){animation-name:right}
 .joint{position:absolute;top:14px;left:14%;right:14%;height:100px;box-sizing:border-box;background:var(--white);border:4px solid var(--main);border-radius:18px;display:flex;flex-direction:column;align-items:center;justify-content:center;gap:6px;box-shadow:6px 7px 0 var(--mint-deep);animation:pop .35s .35s both}.joint span{display:flex;gap:6px}.joint b{font-size:var(--size-body)}
 .dance{position:absolute;bottom:4px;left:50%;margin-left:-60px;--dino:118px}
 dl{display:grid;grid-template-columns:auto 1fr;gap:5px 14px;margin:14px 2px 0;font-size:var(--size-body);line-height:1.6}dt{color:var(--sub)}dd{margin:0;font-weight:700;color:var(--ink)}
 .go{display:block;width:100%;background:var(--main)!important;color:var(--white)!important;border-color:var(--main)!important;border-radius:26px!important;min-height:48px;font-size:var(--size-head)!important;font-weight:700}.go:disabled{opacity:.6}.go.big{margin-top:16px}.quiet.mid{display:block;margin:10px auto 0}
 .plans2{display:grid;gap:10px;margin-top:14px}section{border:1px solid var(--line);border-radius:18px;padding:4px 12px 12px;background:var(--white)}
 .open{display:flex!important;align-items:center;gap:10px;width:100%;text-align:left;border:0!important;background:none;padding:4px 0!important;min-height:54px;color:var(--ink)}.open b{flex:1;min-width:0;font-size:var(--size-body);line-height:1.45}.open :global(>svg:first-child){width:40px;height:40px;flex:none}.open>svg:last-child{width:20px;color:var(--main)}
 section>div{display:grid;grid-template-columns:1fr 1fr;gap:8px}.plan{min-height:58px;padding:7px 8px!important;font-size:var(--size-text)!important;line-height:1.45;border-radius:14px!important;background:var(--white)}.plan span{display:block}.plan .rec{display:table;margin:0 auto 2px}.plan[aria-pressed=true]{background:var(--active)!important;border-color:var(--main)!important;box-shadow:inset 0 0 0 1px var(--main)}
 .shade{position:fixed;inset:0;z-index:19;background:var(--veil)}.ask2{position:fixed;z-index:20;left:0;right:0;bottom:0;max-width:592px;margin:auto;max-height:calc(100dvh - 40px);overflow:auto;box-sizing:border-box;background:var(--white);border-radius:22px 22px 0 0;padding:6px 16px calc(14px + env(safe-area-inset-bottom));box-shadow:0 -10px 34px var(--shade);outline:0}
 .ask2 h2{font-size:var(--size-title);margin:12px 0 8px}ul{list-style:none;margin:0;padding:0;border:1px solid var(--line);border-radius:16px}li{display:flex;align-items:center;gap:11px;padding:10px 12px}li+li{border-top:1px solid var(--line)}li small{display:block;font-size:var(--size-small);color:var(--sub);line-height:1.5}li b{font-size:var(--size-body)}.ask2 p{font-size:var(--size-text);margin:10px 2px 0}.two{display:grid;grid-template-columns:auto 1fr;gap:9px;margin-top:14px}
 @keyframes left{to{transform:translateX(54%) rotate(-5deg);opacity:0}}@keyframes right{to{transform:translateX(-54%) rotate(5deg);opacity:0}}@keyframes pop{from{opacity:0;transform:scale(.8)}}
 @media(prefers-reduced-motion:reduce){.card,.joint{animation-duration:.01s!important;animation-delay:0s!important}}
</style>
